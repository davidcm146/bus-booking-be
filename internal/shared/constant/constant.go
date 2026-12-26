package constant

import "time"

// --- MsgKey is a typed key for i18n message lookup ---
type MsgKey string

// --- Locale represents a supported language ---
type Locale string

const (
	LocaleEN Locale = "en"
	LocaleVI Locale = "vi"
)

// DefaultLocale is the fallback locale when none is detected.
const DefaultLocale = LocaleEN

// --- Validator tags ---
const (
	TagPhone          = "phone"
	TagStrongPassword = "strong_password"
)

// --- Validator constraints ---
const (
	MinPasswordLength = 8
	MaxPasswordBytes  = 72 // bcrypt limit
	PhoneMinDigits    = 10
	PhoneMaxDigits    = 11
	PhoneRegexPattern = `^\+?[0-9]{10,11}$`
)

// --- API error codes ---
const (
	CodeInternalError   = "INTERNAL_ERROR"
	CodeValidationError = "VALIDATION_ERROR"
	CodeBadRequestError = "BAD_REQUEST"
	CodeNotFoundError   = "NOT_FOUND"
	CodeConflictError   = "CONFLICT"
	CodeUnauthorized    = "UNAUTHORIZED"
	CodeForbidden       = "FORBIDDEN"
	CodeTooManyRequests = "TOO_MANY_REQUESTS"
)

// --- Business time zone (Vietnam has no DST, so a fixed UTC+7 offset is exact) ---
const (
	BusinessTimeZoneName   = "Asia/Ho_Chi_Minh"
	BusinessTimeZoneOffset = 7 * 60 * 60
	DateLayout             = "2006-01-02"
)

// --- Trip search ---
const (
	DefaultTripPageSize = 25
	MaxTripPageSize     = 100
)

// --- Other lists ---
const (
	DefaultPageSize = 25
	MaxPageSize     = 100
)

// --- Booking ---
const (
	SeatHoldDuration      = 20 * time.Minute
	BookingExpiryInterval = 5 * time.Second
	BookingExpiryBatch    = 100
	LockBookingExpiry     = 7001 // pg advisory lock id
)

// --- Administrative area search ---
const (
	DefaultAreaPageSize = 25
	MaxAreaPageSize     = 100
)

const (
	PgCodeNotNullViolation    = "23502"
	PgCodeForeignKeyViolation = "23503"
	PgCodeUniqueViolation     = "23505"
	PgCodeCheckViolation      = "23514"
	PgCodeInvalidText         = "22P02"
)

const (
	AuthRateEvery    = 6 * time.Second // 10 lần/phút
	AuthRateBurst    = 5
	BookingRateEvery = 3 * time.Second // 20 lần/phút
	BookingRateBurst = 10
)
