package builtin

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gigabytegrove/monita/plugin/compat"
	"github.com/gin-gonic/gin"
)

const (
	userAgent    = "Monita (+https://github.com/gigabytegrove/monita)"
	maxResponse  = 8 << 20
	maxEventBody = 64 << 10
	parallel     = 8
)

func priorityField() compat.Field {
	return compat.Field{
		Key: "priority", Label: "Priority of problems", Type: compat.FieldNumber, Min: 0, Max: 10,
		Help: "8 or higher puts it under “needs you”.",
	}
}

func checkPriority(value int) error {
	if value < 0 || value > 10 {
		return errors.New("the priority must be between 0 and 10")
	}
	return nil
}

func between(value, low, high int, what string) error {
	if value < low || value > high {
		return fmt.Errorf("%s must be between %d and %d", what, low, high)
	}
	return nil
}

func cleanLines(values []string) []string {
	result := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[strings.ToLower(value)] {
			continue
		}
		seen[strings.ToLower(value)] = true
		result = append(result, value)
	}
	return result
}

func plural(count int, one, many string) string {
	if count == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", count, many)
}

// span describes a length of time in at most two units.
func span(d time.Duration) string {
	if d < time.Minute {
		return "less than a minute"
	}
	minutes := int(d / time.Minute)
	days, hours, rest := minutes/1440, minutes/60%24, minutes%60
	switch {
	case days > 0 && hours > 0:
		return plural(days, "day", "days") + " " + plural(hours, "hour", "hours")
	case days > 0:
		return plural(days, "day", "days")
	case hours > 0 && rest > 0:
		return plural(hours, "hour", "hours") + " " + plural(rest, "minute", "minutes")
	case hours > 0:
		return plural(hours, "hour", "hours")
	default:
		return plural(rest, "minute", "minutes")
	}
}

// inParallel calls fn for 0..count-1 with a limited number at a time.
func inParallel(count int, fn func(index int)) {
	var wait sync.WaitGroup
	slots := make(chan struct{}, parallel)
	for index := range count {
		wait.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wait.Done() }()
			fn(index)
		}()
	}
	wait.Wait()
}

// explain turns a network error into plain words.
func explain(err error) string {
	var (
		dns       *net.DNSError
		netError  net.Error
		authority x509.UnknownAuthorityError
		hostname  x509.HostnameError
		invalid   x509.CertificateInvalidError
		verify    *tls.CertificateVerificationError
	)
	switch {
	case errors.As(err, &dns):
		if dns.IsNotFound {
			return "The name was not found"
		}
		return "The name could not be looked up"
	case errors.As(err, &hostname):
		return "The certificate is for a different name"
	case errors.As(err, &invalid) && invalid.Reason == x509.Expired:
		return "The certificate has expired or is not valid yet"
	case errors.As(err, &authority), errors.As(err, &verify), errors.As(err, &invalid):
		return "The certificate is not trusted"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "The connection was refused"
	case errors.Is(err, os.ErrPermission):
		return "Monita is not allowed to use it"
	case errors.Is(err, os.ErrNotExist):
		return "It was not found on this server"
	case errors.Is(err, syscall.EHOSTUNREACH), errors.Is(err, syscall.ENETUNREACH):
		return "There is no route to it"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netError) && netError.Timeout():
		return "It did not answer in time"
	case errors.Is(err, io.EOF), errors.Is(err, syscall.ECONNRESET):
		return "The connection was closed"
	}
	return "The connection failed"
}

type httpStatusError int

func (e httpStatusError) Error() string { return fmt.Sprintf("it answered with HTTP %d", int(e)) }

func reason(err error) string {
	var status httpStatusError
	if errors.As(err, &status) {
		return fmt.Sprintf("It answered with an error (HTTP %d)", int(status))
	}
	return explain(err)
}

func getJSON(ctx context.Context, client *http.Client, address string, target any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return httpStatusError(response.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(response.Body, maxResponse)).Decode(target)
}

// eventBody reads a limited request body.
func eventBody(ctx *gin.Context) ([]byte, bool) {
	body, err := io.ReadAll(io.LimitReader(ctx.Request.Body, maxEventBody+1))
	if err != nil {
		ctx.AbortWithError(http.StatusBadRequest, errors.New("the event could not be read"))
		return nil, false
	}
	if len(body) > maxEventBody {
		ctx.AbortWithError(http.StatusRequestEntityTooLarge, errors.New("the event is too large"))
		return nil, false
	}
	return body, true
}

// shorten limits text that comes from elsewhere.
func shorten(value string, limit int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return strings.TrimSpace(string(runes[:limit-1])) + "…"
}

// remember adds a value to a list that keeps only its newest entries.
func remember[T any](list []T, value T, limit int) []T {
	list = append(list, value)
	if len(list) > limit {
		list = append([]T(nil), list[len(list)-limit:]...)
	}
	return list
}
