package utils

import (
	"crypto/rand"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
)

// BusinessLocation is Asia/Ho_Chi_Minh (UTC+7, no DST); all local dates and snapshot times use it.
var BusinessLocation = time.FixedZone(constant.BusinessTimeZoneName, constant.BusinessTimeZoneOffset)

func DeferString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ParseLocalDay(value string) (time.Time, error) {
	day, err := time.ParseInLocation(constant.DateLayout, value, BusinessLocation)
	if err != nil {
		return time.Time{}, apperror.BadRequest(i18n.KeyErrorBadRequest)
	}
	return day, nil
}

func Later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

var localPhone = regexp.MustCompile(`^(?:0|84)([0-9]{9})$`)

// NormalizePhone gives a Vietnamese number one form: 0901234567 and 84901234567 become +84901234567.
func NormalizePhone(phone string) string {
	return localPhone.ReplaceAllString(phone, "+84$1")
}

func ToCamelCase(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func Paginate(page, limit, defaultSize, maxSize int) (int, int) {
	if limit <= 0 {
		limit = defaultSize
	}
	limit = min(limit, maxSize)
	return limit, (max(page, 1) - 1) * limit
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// EscapeLike escapes LIKE wildcards so the value is matched literally.
func EscapeLike(s string) string {
	return likeEscaper.Replace(s)
}

func ExtractBearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	return token, true
}

const bookingCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// GenerateBookingCode generates a short, readable reference code e.g. "BB-X7K92M".
func GenerateBookingCode() string {
	b := make([]byte, 6)
	rand.Read(b)
	for i := range b {
		b[i] = bookingCodeAlphabet[int(b[i])%len(bookingCodeAlphabet)]
	}
	return "BB-" + string(b)
}
