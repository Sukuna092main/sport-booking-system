import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { bookingsApi } from "@/lib/api/bookings"
import type {
  BookingStatus,
  CreateBookingPayload,
} from "./types"

/* ------------------------------------------------------------------ */
/*  Query keys                                                        */
/* ------------------------------------------------------------------ */

export const bookingsQueryKeys = {
  all: ["bookings"] as const,
  list: (params?: { page?: number; pageSize?: number; status?: BookingStatus }) =>
    ["bookings", "list", params] as const,
  detail: (id: string) => ["bookings", "detail", id] as const,
}

/* ------------------------------------------------------------------ */
/*  Hooks                                                             */
/* ------------------------------------------------------------------ */

/**
 * useMyBookings — fetch user's bookings list
 */
export function useMyBookings(params?: {
  page?: number
  pageSize?: number
  status?: BookingStatus
}) {
  return useQuery({
    queryKey: bookingsQueryKeys.list(params),
    queryFn: () => bookingsApi.listMyBookings(params),
    staleTime: 1000 * 10,
  })
}

/**
 * useMyBooking — fetch single booking details
 */
export function useMyBooking(bookingId: string) {
  return useQuery({
    queryKey: bookingsQueryKeys.detail(bookingId),
    queryFn: () => bookingsApi.getMyBooking(bookingId).then((r) => r.data),
    enabled: !!bookingId,
    retry: false,
  })
}

/**
 * useCreateBooking — mutation to call POST /bookings
 */
export function useCreateBooking() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: ({
      payload,
      idempotencyKey,
    }: {
      payload: CreateBookingPayload
      idempotencyKey?: string
    }) => bookingsApi.createBooking(payload, idempotencyKey),

    onSuccess: () => {
      // Invalidate queries so lists update
      queryClient.invalidateQueries({ queryKey: bookingsQueryKeys.all })
      // Invalidate court availability so newly booked slots reflect as unavailable
      queryClient.invalidateQueries({ queryKey: ["courts", "availability"] })
    },
  })
}

/**
 * useCancelMyBooking — mutation to call POST /bookings/{id}/cancel
 * On success, refreshes bookings and court availability caches.
 * Failures always reach the caller: only the server may decide a booking is cancelled.
 */
export function useCancelMyBooking() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (bookingId: string) =>
      bookingsApi.cancelMyBooking(bookingId).then((r) => r.data),
    onSuccess: (cancelled) => {
      // Refresh My Bookings list and details
      queryClient.invalidateQueries({ queryKey: bookingsQueryKeys.all })
      queryClient.setQueryData(bookingsQueryKeys.detail(cancelled.id), cancelled)
      // Refresh court availability so freed slots show as available immediately
      queryClient.invalidateQueries({ queryKey: ["courts", "availability"] })
    },
  })
}
