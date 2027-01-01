package repository

import (
	"context"
	"fmt"
	"pico/internal/model"

	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

type DB struct {
	pool *pgxpool.Pool
}

func NewDB(databaseURL string) (*DB, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parsing database URL: %w", err)
	}

	config.MaxConns = 10
	config.MinConns = 2

	pool, err := pgxpool.ConnectConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	return &DB{pool: pool}, nil
}

func (db *DB) Close() {
	db.pool.Close()
}

func (db *DB) Pool() *pgxpool.Pool {
	return db.pool
}

type Repositories struct {
	Users         UserRepo
	Businesses    BusinessRepo
	Plans         PlanRepo
	Subscriptions SubscriptionRepo
	Events        EventRepo
	Guests        GuestRepo
	Photos        PhotoRepo
}

func NewRepositories(db *DB) *Repositories {
	return &Repositories{
		Users:         UserRepo{db: db},
		Businesses:    BusinessRepo{db: db},
		Plans:         PlanRepo{db: db},
		Subscriptions: SubscriptionRepo{db: db},
		Events:        EventRepo{db: db},
		Guests:        GuestRepo{db: db},
		Photos:        PhotoRepo{db: db},
	}
}

// Transaction helper
func (db *DB) WithTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}

	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

// UserRepo operations
type UserRepo struct{ db *DB }

func (r *UserRepo) Create(ctx context.Context, email, passwordHash, name, role string) (*model.User, error) {
	query := `INSERT INTO users (email, password_hash, name, role) VALUES ($1, $2, $3, $4) RETURNING id, email, name, role, created_at`
	var user model.User
	err := r.db.pool.QueryRow(ctx, query, email, passwordHash, name, role).Scan(
		&user.ID, &user.Email, &user.Name, &user.Role, &user.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}
	return &user, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, email, password_hash, name, role, created_at FROM users WHERE email = $1`
	var user model.User
	err := r.db.pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Role, &user.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("fetching user: %w", err)
	}
	return &user, nil
}

func (r *UserRepo) GetAll(ctx context.Context, limit, offset int) ([]model.User, error) {
	query := `SELECT id, email, password_hash, name, role, created_at FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("fetching users: %w", err)
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var user model.User
		if err := rows.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Role, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *UserRepo) Update(ctx context.Context, userID, name, email, role string) error {
	query := `UPDATE users SET name = $1, email = $2, role = $3 WHERE id = $4`
	_, err := r.db.pool.Exec(ctx, query, name, email, role, userID)
	return err
}

func (r *UserRepo) Delete(ctx context.Context, userID string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	return err
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*model.User, error) {
	query := `SELECT id, email, password_hash, name, role, created_at FROM users WHERE id = $1`
	var user model.User
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Role, &user.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching user: %w", err)
	}
	return &user, nil
}

// HasUsableAdmin ignores the seeded admin that migration 004 disabled.
func (r *UserRepo) HasUsableAdmin(ctx context.Context) (bool, error) {
	var ok bool
	err := r.db.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE role = 'admin' AND password_hash <> '!')`).Scan(&ok)
	return ok, err
}

// CreateAdmin adds an admin, or gives the disabled seed admin with this email a password.
// It returns pgx.ErrNoRows when the email belongs to any other account.
func (r *UserRepo) CreateAdmin(ctx context.Context, email, passwordHash string) error {
	tag, err := r.db.pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, name, role) VALUES ($1, $2, 'Platform Admin', 'admin')
		ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash
		WHERE users.role = 'admin' AND users.password_hash = '!'
	`, email, passwordHash)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// BusinessRepo operations
type BusinessRepo struct{ db *DB }

func (r *BusinessRepo) Create(ctx context.Context, userID, name, slug string) (*model.Business, error) {
	query := `INSERT INTO businesses (user_id, name, slug) VALUES ($1, $2, $3) RETURNING id, user_id, name, slug, suspended, created_at`
	var biz model.Business
	err := r.db.pool.QueryRow(ctx, query, userID, name, slug).Scan(
		&biz.ID, &biz.UserID, &biz.Name, &biz.Slug, &biz.Suspended, &biz.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating business: %w", err)
	}
	return &biz, nil
}

func (r *BusinessRepo) GetByID(ctx context.Context, id string) (*model.Business, error) {
	query := `SELECT id, user_id, name, slug, suspended, created_at FROM businesses WHERE id = $1`
	var biz model.Business
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&biz.ID, &biz.UserID, &biz.Name, &biz.Slug, &biz.Suspended, &biz.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching business: %w", err)
	}
	return &biz, nil
}

func (r *BusinessRepo) GetByUserID(ctx context.Context, userID string) (*model.Business, error) {
	query := `SELECT id, user_id, name, slug, suspended, created_at FROM businesses WHERE user_id = $1`
	var biz model.Business
	err := r.db.pool.QueryRow(ctx, query, userID).Scan(
		&biz.ID, &biz.UserID, &biz.Name, &biz.Slug, &biz.Suspended, &biz.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching business by user id: %w", err)
	}
	return &biz, nil
}

func (r *BusinessRepo) GetBySlug(ctx context.Context, slug string) (*model.Business, error) {
	query := `SELECT id, user_id, name, slug, suspended, created_at FROM businesses WHERE slug = $1`
	var biz model.Business
	err := r.db.pool.QueryRow(ctx, query, slug).Scan(
		&biz.ID, &biz.UserID, &biz.Name, &biz.Slug, &biz.Suspended, &biz.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching business: %w", err)
	}
	return &biz, nil
}

func (r *BusinessRepo) GetAll(ctx context.Context, limit, offset int) ([]model.Business, error) {
	query := `SELECT id, user_id, name, slug, suspended, created_at FROM businesses ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("fetching businesses: %w", err)
	}
	defer rows.Close()

	businesses := []model.Business{}
	for rows.Next() {
		var biz model.Business
		if err := rows.Scan(&biz.ID, &biz.UserID, &biz.Name, &biz.Slug, &biz.Suspended, &biz.CreatedAt); err != nil {
			return nil, err
		}
		businesses = append(businesses, biz)
	}
	return businesses, nil
}

func (r *BusinessRepo) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM businesses`).Scan(&count)
	return count, err
}

// SetSuspended returns pgx.ErrNoRows when the business does not exist.
func (r *BusinessRepo) SetSuspended(ctx context.Context, id string, suspended bool) error {
	tag, err := r.db.pool.Exec(ctx, `UPDATE businesses SET suspended = $1 WHERE id = $2`, suspended, id)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}

// IsUserSuspended reports whether the business of this user is suspended. A user without a business is not.
func (r *BusinessRepo) IsUserSuspended(ctx context.Context, userID string) (bool, error) {
	var suspended bool
	err := r.db.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM businesses WHERE user_id = $1 AND suspended)`, userID).Scan(&suspended)
	return suspended, err
}

// PlanRepo operations
type PlanRepo struct{ db *DB }

func (r *PlanRepo) Create(ctx context.Context, plan *model.Plan) (*model.Plan, error) {
	query := `INSERT INTO plans (name, max_photos, max_events, photos_per_guest, max_storage_mb, price, features_json) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`
	err := r.db.pool.QueryRow(ctx, query, plan.Name, plan.MaxPhotos, plan.MaxEvents, plan.PhotosPerGuest, plan.MaxStorageMB, plan.Price, plan.FeaturesJSON).Scan(
		&plan.ID, &plan.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating plan: %w", err)
	}
	return plan, nil
}

func (r *PlanRepo) GetByID(ctx context.Context, id string) (*model.Plan, error) {
	query := `SELECT id, name, max_photos, max_events, photos_per_guest, max_storage_mb, price, COALESCE(features_json, '{}'), created_at FROM plans WHERE id = $1`
	var plan model.Plan
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&plan.ID, &plan.Name, &plan.MaxPhotos, &plan.MaxEvents, &plan.PhotosPerGuest, &plan.MaxStorageMB, &plan.Price, &plan.FeaturesJSON, &plan.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching plan: %w", err)
	}
	return &plan, nil
}

func (r *PlanRepo) GetAll(ctx context.Context) ([]model.Plan, error) {
	query := `SELECT id, name, max_photos, max_events, photos_per_guest, max_storage_mb, price, COALESCE(features_json, '{}'), created_at FROM plans ORDER BY price ASC`
	rows, err := r.db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("fetching plans: %w", err)
	}
	defer rows.Close()

	plans := []model.Plan{}
	for rows.Next() {
		var plan model.Plan
		if err := rows.Scan(&plan.ID, &plan.Name, &plan.MaxPhotos, &plan.MaxEvents, &plan.PhotosPerGuest, &plan.MaxStorageMB, &plan.Price, &plan.FeaturesJSON, &plan.CreatedAt); err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, nil
}

func (r *PlanRepo) Update(ctx context.Context, plan *model.Plan) error {
	query := `UPDATE plans SET name = $1, max_photos = $2, max_events = $3, photos_per_guest = $4, max_storage_mb = $5, price = $6, features_json = $7 WHERE id = $8`
	_, err := r.db.pool.Exec(ctx, query, plan.Name, plan.MaxPhotos, plan.MaxEvents, plan.PhotosPerGuest, plan.MaxStorageMB, plan.Price, plan.FeaturesJSON, plan.ID)
	return err
}

func (r *PlanRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM plans WHERE id = $1`, id)
	return err
}

func (r *PlanRepo) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM plans`).Scan(&count)
	return count, err
}

// SubscriptionRepo operations
type SubscriptionRepo struct{ db *DB }

func (r *SubscriptionRepo) Create(ctx context.Context, businessID, planID string) (*model.Subscription, error) {
	query := `INSERT INTO subscriptions (business_id, plan_id, status) VALUES ($1, $2, 'active') RETURNING id, business_id, plan_id, status, current_period_start, current_period_end, created_at`
	var sub model.Subscription
	err := r.db.pool.QueryRow(ctx, query, businessID, planID).Scan(
		&sub.ID, &sub.BusinessID, &sub.PlanID, &sub.Status, &sub.CurrentPeriodStart, &sub.CurrentPeriodEnd, &sub.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating subscription: %w", err)
	}
	return &sub, nil
}

func (r *SubscriptionRepo) GetByBusinessID(ctx context.Context, businessID string) (*model.Subscription, error) {
	query := `SELECT id, business_id, plan_id, status, current_period_start, current_period_end, created_at FROM subscriptions WHERE business_id = $1 ORDER BY created_at DESC LIMIT 1`
	var sub model.Subscription
	err := r.db.pool.QueryRow(ctx, query, businessID).Scan(
		&sub.ID, &sub.BusinessID, &sub.PlanID, &sub.Status, &sub.CurrentPeriodStart, &sub.CurrentPeriodEnd, &sub.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching subscription: %w", err)
	}
	return &sub, nil
}

// EventRepo operations
type EventRepo struct{ db *DB }

func (r *EventRepo) Create(ctx context.Context, event *model.Event) (*model.Event, error) {
	query := `INSERT INTO events (business_id, name, slug, description, start_date, end_date, status, total_photo_limit, guest_photo_limit, allow_downloads) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id, created_at, updated_at`
	err := r.db.pool.QueryRow(ctx, query, event.BusinessID, event.Name, event.Slug, event.Description, event.StartDate, event.EndDate, event.Status, event.TotalPhotoLimit, event.GuestPhotoLimit, event.AllowDownloads).Scan(
		&event.ID, &event.CreatedAt, &event.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating event: %w", err)
	}
	return event, nil
}

func (r *EventRepo) GetByID(ctx context.Context, id string) (*model.Event, error) {
	query := `SELECT e.id, e.business_id, e.name, e.slug, COALESCE(e.description, ''), e.start_date, e.end_date, e.status, e.total_photo_limit, e.guest_photo_limit, e.allow_downloads, e.created_at, e.updated_at, COALESCE(e.immich_album_id, ''), COALESCE(p.cnt, 0) as photo_count FROM events e LEFT JOIN (SELECT event_id, COUNT(*) as cnt FROM photos WHERE status = 'active' GROUP BY event_id) p ON e.id = p.event_id WHERE e.id = $1`
	var event model.Event
	err := r.db.pool.QueryRow(ctx, query, id).Scan(
		&event.ID, &event.BusinessID, &event.Name, &event.Slug, &event.Description, &event.StartDate, &event.EndDate, &event.Status, &event.TotalPhotoLimit, &event.GuestPhotoLimit, &event.AllowDownloads, &event.CreatedAt, &event.UpdatedAt, &event.ImmichAlbumID, &event.PhotoCount,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching event: %w", err)
	}
	return &event, nil
}

func (r *EventRepo) GetBySlug(ctx context.Context, slug string) (*model.Event, error) {
	query := `SELECT e.id, e.business_id, e.name, e.slug, COALESCE(e.description, ''), e.start_date, e.end_date, e.status, e.total_photo_limit, e.guest_photo_limit, e.allow_downloads, e.created_at, e.updated_at, COALESCE(e.immich_album_id, ''), COALESCE(p.cnt, 0) as photo_count FROM events e LEFT JOIN (SELECT event_id, COUNT(*) as cnt FROM photos WHERE status = 'active' GROUP BY event_id) p ON e.id = p.event_id WHERE e.slug = $1`
	var event model.Event
	err := r.db.pool.QueryRow(ctx, query, slug).Scan(
		&event.ID, &event.BusinessID, &event.Name, &event.Slug, &event.Description, &event.StartDate, &event.EndDate, &event.Status, &event.TotalPhotoLimit, &event.GuestPhotoLimit, &event.AllowDownloads, &event.CreatedAt, &event.UpdatedAt, &event.ImmichAlbumID, &event.PhotoCount,
	)
	if err != nil {
		return nil, fmt.Errorf("fetching event: %w", err)
	}
	return &event, nil
}

func (r *EventRepo) GetByBusinessID(ctx context.Context, businessID string, limit, offset int) ([]model.Event, error) {
	query := `SELECT e.id, e.business_id, e.name, e.slug, COALESCE(e.description, ''), e.start_date, e.end_date, e.status, e.total_photo_limit, e.guest_photo_limit, e.allow_downloads, e.created_at, e.updated_at, COALESCE(p.cnt, 0) as photo_count FROM events e LEFT JOIN (SELECT event_id, COUNT(*) as cnt FROM photos WHERE status = 'active' GROUP BY event_id) p ON e.id = p.event_id WHERE e.business_id = $1 ORDER BY e.created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.pool.Query(ctx, query, businessID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("fetching events: %w", err)
	}
	defer rows.Close()

	events := []model.Event{}
	for rows.Next() {
		var event model.Event
		if err := rows.Scan(&event.ID, &event.BusinessID, &event.Name, &event.Slug, &event.Description, &event.StartDate, &event.EndDate, &event.Status, &event.TotalPhotoLimit, &event.GuestPhotoLimit, &event.AllowDownloads, &event.CreatedAt, &event.UpdatedAt, &event.PhotoCount); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (r *EventRepo) GetAll(ctx context.Context, limit, offset int) ([]model.Event, error) {
	query := `SELECT e.id, e.business_id, e.name, e.slug, COALESCE(e.description, ''), e.start_date, e.end_date, e.status, e.total_photo_limit, e.guest_photo_limit, e.allow_downloads, e.created_at, e.updated_at, COALESCE(p.cnt, 0) as photo_count FROM events e LEFT JOIN (SELECT event_id, COUNT(*) as cnt FROM photos WHERE status = 'active' GROUP BY event_id) p ON e.id = p.event_id ORDER BY e.created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("fetching events: %w", err)
	}
	defer rows.Close()

	events := []model.Event{}
	for rows.Next() {
		var event model.Event
		if err := rows.Scan(&event.ID, &event.BusinessID, &event.Name, &event.Slug, &event.Description, &event.StartDate, &event.EndDate, &event.Status, &event.TotalPhotoLimit, &event.GuestPhotoLimit, &event.AllowDownloads, &event.CreatedAt, &event.UpdatedAt, &event.PhotoCount); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (r *EventRepo) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM events`).Scan(&count)
	return count, err
}

func (r *EventRepo) CountActive(ctx context.Context, businessID string) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE business_id = $1 AND status = 'active'`, businessID).Scan(&count)
	return count, err
}

func (r *EventRepo) Update(ctx context.Context, event *model.Event) error {
	query := `UPDATE events SET name = $1, slug = $2, description = $3, start_date = $4, end_date = $5, status = $6, total_photo_limit = $7, guest_photo_limit = $8, allow_downloads = $9, immich_album_id = $10, updated_at = NOW() WHERE id = $11`
	_, err := r.db.pool.Exec(ctx, query, event.Name, event.Slug, event.Description, event.StartDate, event.EndDate, event.Status, event.TotalPhotoLimit, event.GuestPhotoLimit, event.AllowDownloads, event.ImmichAlbumID, event.ID)
	return err
}

func (r *EventRepo) Close(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `UPDATE events SET status = 'closed', updated_at = NOW() WHERE id = $1`, id)
	return err
}

// GuestRepo operations
type GuestRepo struct{ db *DB }

func (r *GuestRepo) Create(ctx context.Context, guest *model.Guest) (*model.Guest, error) {
	query := `INSERT INTO guests (event_id, guest_token_hash, name, photo_count) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	err := r.db.pool.QueryRow(ctx, query, guest.EventID, guest.GuestToken, guest.Name, guest.PhotoCount).Scan(
		&guest.ID, &guest.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating guest: %w", err)
	}
	return guest, nil
}

func (r *GuestRepo) GetByTokenHash(ctx context.Context, eventID, tokenHash string) (*model.Guest, error) {
	query := `SELECT id, event_id, guest_token_hash, name, photo_count, created_at FROM guests WHERE event_id = $1 AND guest_token_hash = $2`
	var guest model.Guest
	err := r.db.pool.QueryRow(ctx, query, eventID, tokenHash).Scan(
		&guest.ID, &guest.EventID, &guest.GuestToken, &guest.Name, &guest.PhotoCount, &guest.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("guest not found")
		}
		return nil, fmt.Errorf("fetching guest: %w", err)
	}
	return &guest, nil
}

// ReservePhoto counts one more photo for the guest and returns false when limit is reached.
// Check and count are one statement, so parallel uploads cannot pass the limit together.
func (r *GuestRepo) ReservePhoto(ctx context.Context, guestID string, limit int) (bool, error) {
	tag, err := r.db.pool.Exec(ctx, `UPDATE guests SET photo_count = photo_count + 1 WHERE id = $1 AND photo_count < $2`, guestID, limit)
	return tag.RowsAffected() == 1, err
}

func (r *GuestRepo) DecrementPhotoCount(ctx context.Context, guestID string) error {
	_, err := r.db.pool.Exec(ctx, `UPDATE guests SET photo_count = GREATEST(0, photo_count - 1) WHERE id = $1`, guestID)
	return err
}

func (r *GuestRepo) CountByEvent(ctx context.Context, eventID string) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM guests WHERE event_id = $1`, eventID).Scan(&count)
	return count, err
}

func (r *GuestRepo) CountGuestsByBusiness(ctx context.Context, businessID string) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM guests g
		JOIN events e ON g.event_id = e.id
		WHERE e.business_id = $1
	`, businessID).Scan(&count)
	return count, err
}

func (r *GuestRepo) GetPhotoCount(ctx context.Context, guestID string) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `SELECT photo_count FROM guests WHERE id = $1`, guestID).Scan(&count)
	return count, err
}

// PhotoRepo operations
type PhotoRepo struct{ db *DB }

func (r *PhotoRepo) Create(ctx context.Context, photo *model.Photo) (*model.Photo, error) {
	query := `INSERT INTO photos (event_id, guest_id, storage_path, thumbnail_path, url, thumbnail_url, immich_asset_id, original_filename, file_size_bytes, mime_type, width, height, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id, url, thumbnail_url, created_at`
	err := r.db.pool.QueryRow(ctx, query, photo.EventID, photo.GuestID, photo.StoragePath, photo.ThumbnailPath, photo.URL, photo.ThumbnailURL, photo.ImmichAssetID, photo.OriginalFilename, photo.FileSizeBytes, photo.MimeType, photo.Width, photo.Height, photo.Status).Scan(
		&photo.ID, &photo.URL, &photo.ThumbnailURL, &photo.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating photo: %w", err)
	}
	return photo, nil
}

func (r *PhotoRepo) Update(ctx context.Context, photo *model.Photo) error {
	query := `UPDATE photos SET storage_path = $1, thumbnail_path = $2, url = $3, thumbnail_url = $4 WHERE id = $5`
	_, err := r.db.pool.Exec(ctx, query, photo.StoragePath, photo.ThumbnailPath, photo.URL, photo.ThumbnailURL, photo.ID)
	return err
}

func (r *PhotoRepo) GetByID(ctx context.Context, id string) (*model.Photo, error) {
	query := `SELECT id, event_id, guest_id, storage_path, thumbnail_path, url, thumbnail_url, COALESCE(immich_asset_id, ''), original_filename, file_size_bytes, mime_type, width, height, status, created_at FROM photos WHERE id = $1`
	var photo model.Photo
	err := r.db.pool.QueryRow(ctx, query, id).Scan(&photo.ID, &photo.EventID, &photo.GuestID, &photo.StoragePath, &photo.ThumbnailPath, &photo.URL, &photo.ThumbnailURL, &photo.ImmichAssetID, &photo.OriginalFilename, &photo.FileSizeBytes, &photo.MimeType, &photo.Width, &photo.Height, &photo.Status, &photo.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("fetching photo: %w", err)
	}
	return &photo, nil
}

func (r *PhotoRepo) GetByGuest(ctx context.Context, guestID string, limit, offset int) ([]model.Photo, error) {
	query := `SELECT id, event_id, guest_id, storage_path, thumbnail_path, url, thumbnail_url, COALESCE(immich_asset_id, ''), original_filename, file_size_bytes, mime_type, width, height, status, created_at FROM photos WHERE guest_id = $1 AND status = 'active' ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.pool.Query(ctx, query, guestID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("fetching guest photos: %w", err)
	}
	defer rows.Close()

	photos := []model.Photo{}
	for rows.Next() {
		var photo model.Photo
		if err := rows.Scan(&photo.ID, &photo.EventID, &photo.GuestID, &photo.StoragePath, &photo.ThumbnailPath, &photo.URL, &photo.ThumbnailURL, &photo.ImmichAssetID, &photo.OriginalFilename, &photo.FileSizeBytes, &photo.MimeType, &photo.Width, &photo.Height, &photo.Status, &photo.CreatedAt); err != nil {
			return nil, err
		}
		photos = append(photos, photo)
	}
	return photos, nil
}

func (r *PhotoRepo) GetByEvent(ctx context.Context, eventID string, limit, offset int) ([]model.Photo, error) {
	query := `SELECT id, event_id, guest_id, storage_path, thumbnail_path, url, thumbnail_url, COALESCE(immich_asset_id, ''), original_filename, file_size_bytes, mime_type, width, height, status, created_at FROM photos WHERE event_id = $1 AND status = 'active' ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.pool.Query(ctx, query, eventID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("fetching photos: %w", err)
	}
	defer rows.Close()

	photos := []model.Photo{}
	for rows.Next() {
		var photo model.Photo
		if err := rows.Scan(&photo.ID, &photo.EventID, &photo.GuestID, &photo.StoragePath, &photo.ThumbnailPath, &photo.URL, &photo.ThumbnailURL, &photo.ImmichAssetID, &photo.OriginalFilename, &photo.FileSizeBytes, &photo.MimeType, &photo.Width, &photo.Height, &photo.Status, &photo.CreatedAt); err != nil {
			return nil, err
		}
		photos = append(photos, photo)
	}
	return photos, nil
}

func (r *PhotoRepo) SearchByEvent(ctx context.Context, eventID, keyword string, limit, offset int) ([]model.Photo, error) {
	query := `SELECT id, event_id, guest_id, storage_path, thumbnail_path, url, thumbnail_url, COALESCE(immich_asset_id, ''), original_filename, file_size_bytes, mime_type, width, height, status, created_at FROM photos WHERE event_id = $1 AND status = 'active' AND (original_filename ILIKE $2 OR EXISTS (SELECT 1 FROM guests g WHERE g.id = photos.guest_id AND g.name ILIKE $2)) ORDER BY created_at DESC LIMIT $3 OFFSET $4`
	rows, err := r.db.pool.Query(ctx, query, eventID, "%"+keyword+"%", limit, offset)
	if err != nil {
		return nil, fmt.Errorf("searching photos: %w", err)
	}
	defer rows.Close()

	photos := []model.Photo{}
	for rows.Next() {
		var photo model.Photo
		if err := rows.Scan(&photo.ID, &photo.EventID, &photo.GuestID, &photo.StoragePath, &photo.ThumbnailPath, &photo.URL, &photo.ThumbnailURL, &photo.ImmichAssetID, &photo.OriginalFilename, &photo.FileSizeBytes, &photo.MimeType, &photo.Width, &photo.Height, &photo.Status, &photo.CreatedAt); err != nil {
			return nil, err
		}
		photos = append(photos, photo)
	}
	return photos, nil
}

func (r *PhotoRepo) CountByEvent(ctx context.Context, eventID string) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE event_id = $1 AND status = 'active'`, eventID).Scan(&count)
	return count, err
}

func (r *PhotoRepo) CountAll(ctx context.Context) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM photos WHERE status = 'active'`).Scan(&count)
	return count, err
}

func (r *PhotoRepo) CountByBusiness(ctx context.Context, businessID string) (int, error) {
	var count int
	err := r.db.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM photos p
		JOIN events e ON p.event_id = e.id
		WHERE e.business_id = $1 AND p.status = 'active'
	`, businessID).Scan(&count)
	return count, err
}

func (r *PhotoRepo) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `UPDATE photos SET status = 'deleted' WHERE id = $1`, id)
	return err
}

func (r *PhotoRepo) GetEventPhotoCounts(ctx context.Context, businessID string) ([]model.EventPhotoCount, error) {
	query := `
		SELECT e.id, e.name, COALESCE(p.cnt, 0), COALESCE(g.cnt, 0)
		FROM events e
		LEFT JOIN (SELECT event_id, COUNT(*) as cnt FROM photos WHERE status = 'active' GROUP BY event_id) p ON e.id = p.event_id
		LEFT JOIN (SELECT event_id, COUNT(*) as cnt FROM guests GROUP BY event_id) g ON e.id = g.event_id
		WHERE e.business_id = $1
		ORDER BY e.created_at DESC
	`
	rows, err := r.db.pool.Query(ctx, query, businessID)
	if err != nil {
		return nil, fmt.Errorf("fetching event photo counts: %w", err)
	}
	defer rows.Close()

	results := []model.EventPhotoCount{}
	for rows.Next() {
		var epc model.EventPhotoCount
		if err := rows.Scan(&epc.EventID, &epc.EventName, &epc.PhotoCount, &epc.GuestCount); err != nil {
			return nil, err
		}
		results = append(results, epc)
	}
	return results, nil
}

func (r *PhotoRepo) SumStorageUsed(ctx context.Context, businessID string) (float64, error) {
	var totalBytes *int64
	err := r.db.pool.QueryRow(ctx, `
		SELECT SUM(p.file_size_bytes)
		FROM photos p
		JOIN events e ON p.event_id = e.id
		WHERE e.business_id = $1 AND p.status = 'active'
	`, businessID).Scan(&totalBytes)
	if err != nil {
		return 0, err
	}
	if totalBytes == nil {
		return 0, nil
	}
	return float64(*totalBytes) / (1024 * 1024), nil
}

func (r *PhotoRepo) SumTotalStorage(ctx context.Context) (float64, error) {
	var totalBytes *int64
	err := r.db.pool.QueryRow(ctx, `SELECT SUM(file_size_bytes) FROM photos WHERE status = 'active'`).Scan(&totalBytes)
	if err != nil {
		return 0, err
	}
	if totalBytes == nil {
		return 0, nil
	}
	return float64(*totalBytes) / (1024 * 1024), nil
}

func (r *PhotoRepo) GetRecentUploads(ctx context.Context, days int) ([]model.UploadTrend, error) {
	query := `
		SELECT DATE(created_at) as date, COUNT(*) as count
		FROM photos
		WHERE status = 'active' AND created_at >= NOW() - INTERVAL '%d days'
		GROUP BY DATE(created_at)
		ORDER BY date ASC
	`
	rows, err := r.db.pool.Query(ctx, fmt.Sprintf(query, days))
	if err != nil {
		return nil, fmt.Errorf("fetching recent uploads: %w", err)
	}
	defer rows.Close()

	trends := []model.UploadTrend{}
	for rows.Next() {
		var t model.UploadTrend
		if err := rows.Scan(&t.Date, &t.Count); err != nil {
			return nil, err
		}
		trends = append(trends, t)
	}
	return trends, nil
}

func (r *PhotoRepo) GetTopEvents(ctx context.Context, limit int) ([]model.EventSummary, error) {
	query := `
		SELECT e.id, e.name, COUNT(p.id) as photo_count, b.name as business_name
		FROM events e
		JOIN businesses b ON e.business_id = b.id
		LEFT JOIN photos p ON e.id = p.event_id AND p.status = 'active'
		GROUP BY e.id, e.name, b.name
		ORDER BY photo_count DESC
		LIMIT $1
	`
	rows, err := r.db.pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("fetching top events: %w", err)
	}
	defer rows.Close()

	events := []model.EventSummary{}
	for rows.Next() {
		var e model.EventSummary
		if err := rows.Scan(&e.EventID, &e.EventName, &e.PhotoCount, &e.BusinessName); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, nil
}
