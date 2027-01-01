package service

import (
	"context"
	"errors"
	"fmt"
	"pico/internal/auth"
	"pico/internal/config"
	"pico/internal/model"
	"pico/internal/repository"
	"pico/internal/storage"
	"pico/internal/util"
	"time"

	"github.com/google/uuid"
)

type Services struct {
	Auth      *auth.Service
	Business  *BusinessService
	Event     *EventService
	Photo     *PhotoService
	Guest     *GuestService
	Admin     *AdminService
	storage   storage.Storage
	repo      *repository.Repositories
	config    *config.Config
	photoProc *util.ImageProcessor
	qrGen     *util.QRGenerator
}

func NewServices(repo *repository.Repositories, store storage.Storage, imageProc *util.ImageProcessor, qrGen *util.QRGenerator, cfg *config.Config) *Services {
	s := &Services{
		Auth:      auth.NewService(cfg),
		storage:   store,
		repo:      repo,
		config:    cfg,
		photoProc: imageProc,
		qrGen:     qrGen,
	}
	s.Business = &BusinessService{s: s}
	s.Event = &EventService{s: s}
	s.Photo = &PhotoService{s: s}
	s.Guest = &GuestService{s: s}
	s.Admin = &AdminService{s: s}
	return s
}

func (s *Services) GetStorage() storage.Storage {
	return s.storage
}

func (s *Services) GetPhotoProcessor() *util.ImageProcessor {
	return s.photoProc
}

// Auth helper methods
func (s *Services) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	return s.repo.Users.GetByEmail(ctx, email)
}

// BusinessService
type BusinessService struct {
	s *Services
}

func (bs *BusinessService) Register(ctx context.Context, email, password, name, businessName string) (*model.User, *model.Business, error) {
	if _, err := bs.s.repo.Users.GetByEmail(ctx, email); err == nil {
		return nil, nil, fmt.Errorf("email already registered")
	}

	hash, err := bs.s.Auth.HashPassword(password)
	if err != nil {
		return nil, nil, fmt.Errorf("hashing password: %w", err)
	}

	user, err := bs.s.repo.Users.Create(ctx, email, hash, name, "business")
	if err != nil {
		return nil, nil, fmt.Errorf("creating user: %w", err)
	}

	slug := fmt.Sprintf("%s-%s", generateSlug(businessName), uuid.New().String()[:8])
	biz, err := bs.s.repo.Businesses.Create(ctx, user.ID, businessName, slug)
	if err != nil {
		return nil, nil, fmt.Errorf("creating business: %w", err)
	}

	plans, err := bs.s.repo.Plans.GetAll(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("fetching plans: %w", err)
	}
	if len(plans) == 0 {
		return nil, nil, fmt.Errorf("no subscription plans available")
	}
	if _, err := bs.s.repo.Subscriptions.Create(ctx, biz.ID, plans[0].ID); err != nil {
		return nil, nil, fmt.Errorf("creating subscription: %w", err)
	}

	return user, biz, nil
}

func (bs *BusinessService) GetByUserID(ctx context.Context, userID string) (*model.Business, error) {
	return bs.s.repo.Businesses.GetByUserID(ctx, userID)
}

// IsUserSuspended reports whether the business of this user is suspended.
func (bs *BusinessService) IsUserSuspended(ctx context.Context, userID string) (bool, error) {
	return bs.s.repo.Businesses.IsUserSuspended(ctx, userID)
}

// IsSuspended reports whether this business is suspended.
func (bs *BusinessService) IsSuspended(ctx context.Context, businessID string) (bool, error) {
	business, err := bs.s.repo.Businesses.GetByID(ctx, businessID)
	if err != nil {
		return false, err
	}
	return business.Suspended, nil
}

func (bs *BusinessService) GetStats(ctx context.Context, businessID string) (*model.DashboardStats, error) {
	activeEvents, _ := bs.s.repo.Events.CountActive(ctx, businessID)
	totalPhotos, _ := bs.s.repo.Photos.CountByBusiness(ctx, businessID)
	storageMB, _ := bs.s.repo.Photos.SumStorageUsed(ctx, businessID)
	perEvent, _ := bs.s.repo.Photos.GetEventPhotoCounts(ctx, businessID)
	totalGuests, _ := bs.s.repo.Guests.CountGuestsByBusiness(ctx, businessID)

	events, err := bs.s.repo.Events.GetByBusinessID(ctx, businessID, 1000, 0)
	if err != nil {
		return nil, err
	}

	sub, _ := bs.s.repo.Subscriptions.GetByBusinessID(ctx, businessID)
	remainingPhotos := 0
	if sub != nil {
		plan, err := bs.s.repo.Plans.GetByID(ctx, sub.PlanID)
		if err == nil && plan != nil {
			remainingPhotos = plan.MaxPhotos - totalPhotos
			if remainingPhotos < 0 {
				remainingPhotos = 0
			}
		}
	}

	return &model.DashboardStats{
		TotalEvents:     len(events),
		ActiveEvents:    activeEvents,
		TotalPhotos:     totalPhotos,
		RemainingPhotos: remainingPhotos,
		StorageUsedMB:   storageMB,
		TotalGuests:     totalGuests,
		PhotosPerEvent:  perEvent,
	}, nil
}

// EventService
type EventService struct {
	s *Services
}

func (es *EventService) Create(ctx context.Context, businessID, name, slug, description string, startDate, endDate time.Time, allowDownloads bool, totalPhotoLimit, guestPhotoLimit int) (*model.Event, error) {
	activeCount, err := es.s.repo.Events.CountActive(ctx, businessID)
	if err != nil {
		return nil, err
	}

	sub, err := es.s.repo.Subscriptions.GetByBusinessID(ctx, businessID)
	if err != nil {
		return nil, fmt.Errorf("no active subscription")
	}

	plan, err := es.s.repo.Plans.GetByID(ctx, sub.PlanID)
	if err != nil {
		return nil, fmt.Errorf("invalid subscription plan")
	}

	if activeCount >= plan.MaxEvents {
		return nil, fmt.Errorf("maximum active events reached for your plan (%d)", plan.MaxEvents)
	}

	if totalPhotoLimit <= 0 {
		totalPhotoLimit = plan.MaxPhotos
	}
	if guestPhotoLimit <= 0 {
		guestPhotoLimit = plan.PhotosPerGuest
	}

	now := time.Now()
	if startDate.Before(now.Truncate(24 * time.Hour)) {
		return nil, fmt.Errorf("start date cannot be in the past")
	}
	if endDate.Before(startDate) {
		return nil, fmt.Errorf("end date must be after start date")
	}

	event := &model.Event{
		BusinessID:      businessID,
		Name:            name,
		Slug:            slug,
		Description:     description,
		StartDate:       startDate,
		EndDate:         endDate,
		Status:          "active",
		TotalPhotoLimit: totalPhotoLimit,
		GuestPhotoLimit: guestPhotoLimit,
		AllowDownloads:  allowDownloads,
	}

	event, err = es.s.repo.Events.Create(ctx, event)
	if err != nil {
		return nil, err
	}

	// Create Immich album for this event
	if immichStore, ok := es.s.storage.(*storage.ImmichStorage); ok {
		business, err := es.s.repo.Businesses.GetByID(ctx, businessID)
		if err == nil {
			albumName := fmt.Sprintf("%s - %s", business.Name, name)
			albumID, err := immichStore.CreateAlbum(albumName, description)
			if err == nil && albumID != "" {
				event.ImmichAlbumID = albumID
				es.s.repo.Events.Update(ctx, event)
			}
		}
	}

	return event, nil
}

func (es *EventService) GetByID(ctx context.Context, id string) (*model.Event, error) {
	return es.s.repo.Events.GetByID(ctx, id)
}

func (es *EventService) GetBySlug(ctx context.Context, slug string) (*model.Event, error) {
	return es.s.repo.Events.GetBySlug(ctx, slug)
}

func (es *EventService) GetByBusinessID(ctx context.Context, businessID string, limit, offset int) ([]model.Event, error) {
	return es.s.repo.Events.GetByBusinessID(ctx, businessID, limit, offset)
}

func (es *EventService) Update(ctx context.Context, event *model.Event) error {
	return es.s.repo.Events.Update(ctx, event)
}

func (es *EventService) Close(ctx context.Context, id string) error {
	return es.s.repo.Events.Close(ctx, id)
}

// GuestService
type GuestService struct {
	s *Services
}

func (gs *GuestService) RegisterOrGet(ctx context.Context, eventID, name string) (*model.Guest, string, error) {
	token := uuid.New().String()
	tokenHash := auth.HashGuestToken(token)

	existing, err := gs.s.repo.Guests.GetByTokenHash(ctx, eventID, tokenHash)
	if err == nil {
		return existing, token, nil
	}

	guest := &model.Guest{
		EventID:    eventID,
		GuestToken: tokenHash,
		Name:       name,
	}

	created, err := gs.s.repo.Guests.Create(ctx, guest)
	if err != nil {
		return nil, "", err
	}

	return created, token, nil
}

func (gs *GuestService) GetByToken(ctx context.Context, eventID, token string) (*model.Guest, error) {
	tokenHash := auth.HashGuestToken(token)
	return gs.s.repo.Guests.GetByTokenHash(ctx, eventID, tokenHash)
}

// ReservePhoto counts one more photo for the guest and returns false when limit is reached.
func (gs *GuestService) ReservePhoto(ctx context.Context, guestID string, limit int) (bool, error) {
	return gs.s.repo.Guests.ReservePhoto(ctx, guestID, limit)
}

// ReleasePhoto gives a reserved place back after a failed upload, also when the guest has left the page.
func (gs *GuestService) ReleasePhoto(ctx context.Context, guestID string) error {
	return gs.s.repo.Guests.DecrementPhotoCount(context.WithoutCancel(ctx), guestID)
}

func (gs *GuestService) GetPhotoCount(ctx context.Context, guestID string) (int, error) {
	return gs.s.repo.Guests.GetPhotoCount(ctx, guestID)
}

// PhotoService
type PhotoService struct {
	s *Services
}

func (ps *PhotoService) Upload(ctx context.Context, eventID, guestID string, fileBytes []byte, filename, contentType string) (*model.Photo, error) {
	if err := ps.s.photoProc.ValidateFile(int64(len(fileBytes)), contentType); err != nil {
		return nil, err
	}

	// Check storage limits
	event, err := ps.s.repo.Events.GetByID(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("event not found")
	}

	business, err := ps.s.repo.Businesses.GetByID(ctx, event.BusinessID)
	if err == nil {
		sub, err := ps.s.repo.Subscriptions.GetByBusinessID(ctx, business.ID)
		if err == nil && sub != nil {
			plan, err := ps.s.repo.Plans.GetByID(ctx, sub.PlanID)
			if err == nil && plan != nil {
				currentStorage, _ := ps.s.repo.Photos.SumStorageUsed(ctx, business.ID)
				newStorageMB := float64(len(fileBytes)) / (1024 * 1024)
				if currentStorage+newStorageMB > float64(plan.MaxStorageMB) {
					return nil, fmt.Errorf("storage limit reached (%d MB)", plan.MaxStorageMB)
				}
			}
		}
	}

	processed, width, height, err := ps.s.photoProc.ProcessImage(fileBytes, ps.s.config.ImageMaxWidth, ps.s.config.ImageQuality)
	if err != nil {
		return nil, fmt.Errorf("processing image: %w", err)
	}

	thumbnail, err := ps.s.photoProc.GenerateThumbnail(processed, ps.s.config.ThumbnailWidth)
	if err != nil {
		return nil, fmt.Errorf("generating thumbnail: %w", err)
	}

	var assetID, photoPath, thumbPath string

	if immichStore, ok := ps.s.storage.(*storage.ImmichStorage); ok {
		file := storage.BytesToMultipartFile(processed)
		assetID, err = immichStore.Save(file, filename)
		if err != nil {
			return nil, fmt.Errorf("uploading to Immich: %w", err)
		}
		photoPath = assetID
		thumbPath = assetID
	} else {
		photoPath = "temp"
		thumbPath = "temp_thumb"
	}

	photo := &model.Photo{
		EventID:          eventID,
		GuestID:          guestID,
		StoragePath:      photoPath,
		ThumbnailPath:    thumbPath,
		URL:              "",
		ThumbnailURL:     "",
		ImmichAssetID:    assetID,
		OriginalFilename: filename,
		FileSizeBytes:    int64(len(processed)),
		MimeType:         "image/jpeg",
		Width:            width,
		Height:           height,
		Status:           "active",
	}

	created, err := ps.s.repo.Photos.Create(ctx, photo)
	if err != nil {
		return nil, err
	}

	if _, ok := ps.s.storage.(*storage.ImmichStorage); !ok {
		photoPath = fmt.Sprintf("%s/%s.jpg", eventID, created.ID)
		thumbPath = fmt.Sprintf("%s/%s_thumb.jpg", eventID, created.ID)
		fullPhotoPath := ps.s.storage.GetFullPath(photoPath)
		fullThumbPath := ps.s.storage.GetFullPath(thumbPath)

		if err := ps.s.storage.SaveBytes(fullPhotoPath, processed); err != nil {
			return nil, fmt.Errorf("saving photo: %w", err)
		}
		if err := ps.s.storage.SaveBytes(fullThumbPath, thumbnail); err != nil {
			return nil, fmt.Errorf("saving thumbnail: %w", err)
		}

		created.StoragePath = photoPath
		created.ThumbnailPath = thumbPath
	}

	created.URL = fmt.Sprintf("/photos/%s", created.ID)
	created.ThumbnailURL = fmt.Sprintf("/photos/%s/thumb", created.ID)
	if err := ps.s.repo.Photos.Update(ctx, created); err != nil {
		return nil, fmt.Errorf("updating photo: %w", err)
	}

	return created, nil
}

func (ps *PhotoService) UploadWithAlbum(ctx context.Context, eventID, guestID string, fileBytes []byte, filename, contentType string) (*model.Photo, error) {
	photo, err := ps.Upload(ctx, eventID, guestID, fileBytes, filename, contentType)
	if err != nil {
		return nil, err
	}

	if event, err := ps.s.repo.Events.GetByID(ctx, eventID); err == nil && event.ImmichAlbumID != "" {
		if immichStore, ok := ps.s.storage.(*storage.ImmichStorage); ok {
			immichStore.AddToAlbum(photo.ImmichAssetID, event.ImmichAlbumID)
		}
	}

	return photo, nil
}

func (ps *PhotoService) GetByEvent(ctx context.Context, eventID string, limit, offset int) ([]model.Photo, error) {
	return ps.s.repo.Photos.GetByEvent(ctx, eventID, limit, offset)
}

func (ps *PhotoService) CountByEvent(ctx context.Context, eventID string) (int, error) {
	return ps.s.repo.Photos.CountByEvent(ctx, eventID)
}

func (ps *PhotoService) GetByID(ctx context.Context, id string) (*model.Photo, error) {
	return ps.s.repo.Photos.GetByID(ctx, id)
}

func (ps *PhotoService) GetByGuest(ctx context.Context, guestID string, limit, offset int) ([]model.Photo, error) {
	return ps.s.repo.Photos.GetByGuest(ctx, guestID, limit, offset)
}

func (ps *PhotoService) Delete(ctx context.Context, photoID, businessID string) error {
	photo, err := ps.s.repo.Photos.GetByID(ctx, photoID)
	if err != nil || photo.Status != "active" {
		return fmt.Errorf("photo not found")
	}

	event, err := ps.s.repo.Events.GetByID(ctx, photo.EventID)
	if err != nil {
		return fmt.Errorf("event not found")
	}

	if event.BusinessID != businessID {
		return fmt.Errorf("access denied")
	}

	if photo.ImmichAssetID != "" {
		if immichStore, ok := ps.s.storage.(*storage.ImmichStorage); ok {
			if err := immichStore.Delete(photo.ImmichAssetID); err != nil {
				return fmt.Errorf("deleting from Immich: %w", err)
			}
		}
	}

	if err := ps.s.repo.Photos.Delete(ctx, photoID); err != nil {
		return fmt.Errorf("deleting photo: %w", err)
	}

	if photo.GuestID != "" {
		if err := ps.s.repo.Guests.DecrementPhotoCount(ctx, photo.GuestID); err != nil {
			// Log but don't fail
		}
	}

	return nil
}

func (ps *PhotoService) SearchByEvent(ctx context.Context, eventID, keyword string, limit, offset int) ([]model.Photo, error) {
	return ps.s.repo.Photos.SearchByEvent(ctx, eventID, keyword, limit, offset)
}

func (ps *PhotoService) GenerateQR(ctx context.Context, url string, size int) ([]byte, error) {
	return ps.s.qrGen.GeneratePNG(url, size)
}

// AdminService
type AdminService struct {
	s *Services
}

// EnsureAdmin creates the first admin. It does nothing when a usable admin exists,
// so a later password change is never overwritten.
func (as *AdminService) EnsureAdmin(ctx context.Context, email, password string) error {
	ok, err := as.s.repo.Users.HasUsableAdmin(ctx)
	if err != nil || ok {
		return err
	}
	if email == "" || password == "" {
		return errors.New("there is no admin account; set ADMIN_EMAIL and ADMIN_PASSWORD and restart")
	}
	hash, err := as.s.Auth.HashPassword(password)
	if err != nil {
		return err
	}
	if err := as.s.repo.Users.CreateAdmin(ctx, email, hash); err != nil {
		return fmt.Errorf("creating admin (is ADMIN_EMAIL used by another account?): %w", err)
	}
	return nil
}

func (as *AdminService) ListAllUsers(ctx context.Context, limit, offset int) ([]model.User, error) {
	return as.s.repo.Users.GetAll(ctx, limit, offset)
}

func (as *AdminService) UpdateUser(ctx context.Context, userID, name, email, role string) error {
	return as.s.repo.Users.Update(ctx, userID, name, email, role)
}

func (as *AdminService) DeleteUser(ctx context.Context, userID string) error {
	return as.s.repo.Users.Delete(ctx, userID)
}

func (as *AdminService) GetStats(ctx context.Context) (*model.AdminStats, error) {
	totalBiz, _ := as.s.repo.Businesses.Count(ctx)
	totalEvents, _ := as.s.repo.Events.Count(ctx)
	totalPhotos, _ := as.s.repo.Photos.CountAll(ctx)
	totalStorage, _ := as.s.repo.Photos.SumTotalStorage(ctx)
	activePlans, _ := as.s.repo.Plans.Count(ctx)

	recentUploads, _ := as.s.repo.Photos.GetRecentUploads(ctx, 7)
	topEvents, _ := as.s.repo.Photos.GetTopEvents(ctx, 5)

	return &model.AdminStats{
		TotalBusinesses: totalBiz,
		TotalEvents:     totalEvents,
		TotalPhotos:     totalPhotos,
		TotalStorageMB:  totalStorage,
		ActivePlans:     activePlans,
		RecentUploads:   recentUploads,
		TopEvents:       topEvents,
	}, nil
}

func (as *AdminService) ListPlans(ctx context.Context) ([]model.Plan, error) {
	return as.s.repo.Plans.GetAll(ctx)
}

func (as *AdminService) CreatePlan(ctx context.Context, plan *model.Plan) (*model.Plan, error) {
	return as.s.repo.Plans.Create(ctx, plan)
}

func (as *AdminService) UpdatePlan(ctx context.Context, plan *model.Plan) error {
	return as.s.repo.Plans.Update(ctx, plan)
}

func (as *AdminService) DeletePlan(ctx context.Context, id string) error {
	return as.s.repo.Plans.Delete(ctx, id)
}

func (as *AdminService) GetPlanByID(ctx context.Context, id string) (*model.Plan, error) {
	return as.s.repo.Plans.GetByID(ctx, id)
}

func (as *AdminService) ListAllBusinesses(ctx context.Context, limit, offset int) ([]model.Business, error) {
	return as.s.repo.Businesses.GetAll(ctx, limit, offset)
}

func (as *AdminService) ListAllEvents(ctx context.Context, limit, offset int) ([]model.Event, error) {
	return as.s.repo.Events.GetAll(ctx, limit, offset)
}

func (as *AdminService) SuspendBusiness(ctx context.Context, businessID string, suspended bool) error {
	return as.s.repo.Businesses.SetSuspended(ctx, businessID, suspended)
}

func generateSlug(name string) string {
	result := ""
	for _, c := range name {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			result += string(c)
		} else if c >= 'A' && c <= 'Z' {
			result += string(c + 32)
		} else if c == ' ' || c == '-' || c == '_' {
			if len(result) > 0 && result[len(result)-1] != '-' {
				result += "-"
			}
		}
	}
	if len(result) > 50 {
		result = result[:50]
	}
	if len(result) == 0 {
		result = "event"
	}
	return result
}
