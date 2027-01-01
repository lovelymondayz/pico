import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { listEventPhotos, listPhotos, searchPhotos, type Photo } from '../services/api'
import { messageOf } from './format'

const PAGE = 60

/**
 * The photos of one event, newest first, page by page, optionally filtered by a search text.
 * With `ownEventId` they come from the owner's route, which also works for a closed event.
 */
export function usePhotos(slug: string | undefined, search = '', ownEventId = '') {
  const [photos, setPhotos] = useState<Photo[]>([])
  const [total, setTotal] = useState(0)
  const [hasMore, setHasMore] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [numbers, setNumbers] = useState<Map<string, number>>(new Map())
  const request = useRef(0)

  const load = useCallback(
    async (offset: number) => {
      if (!slug) return
      const current = ++request.current
      setLoading(true)
      try {
        const res = ownEventId
          ? await listEventPhotos(ownEventId, PAGE, offset)
          : search
            ? await searchPhotos(slug, search, PAGE, offset)
            : await listPhotos(slug, PAGE, offset)
        // A slower answer to an older search must not replace a newer one.
        if (current !== request.current) return
        const page: Photo[] = res.photos || []
        setPhotos((old) => {
          if (offset === 0) return page
          const known = new Set(old.map((p) => p.id))
          return [...old, ...page.filter((p) => !known.has(p.id))]
        })
        setHasMore(page.length === PAGE)
        setTotal(res.total ?? page.length)
        if (!search) {
          setNumbers((old) => {
            const next = new Map(old)
            page.forEach((p, i) => next.set(p.id, res.total - offset - i))
            return next
          })
        }
        setError('')
      } catch (err) {
        if (current === request.current) setError(messageOf(err, 'The server did not answer.'))
      } finally {
        if (current === request.current) setLoading(false)
      }
    },
    [slug, search, ownEventId],
  )

  useEffect(() => {
    load(0)
  }, [load])

  const reload = useCallback(() => load(0), [load])
  const loadMore = useCallback(() => load(photos.length), [load, photos.length])
  return useMemo(
    () => ({ photos, total, numbers, hasMore, loading, error, reload, loadMore }),
    [photos, total, numbers, hasMore, loading, error, reload, loadMore],
  )
}
