package shortcode

import (
	"crypto/rand"
	"errors"
	"math/big"
	"regexp"
	"strings"
)

// lower, upper, digits, and alphabet define the character sets used for generating random short codes.
const (
	lower    = "abcdefghijklmnopqrstuvwxyz"
	upper    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits   = "0123456789"
	alphanum = lower + upper + digits
)

// Errors definitions
var (
	ErrInvalidAlias  = errors.New("invalid alias format")
	ErrReservedAlias = errors.New("that alias is reserved")
)

// reserved is a set of reserved aliases that cannot be used for short codes.
var reserved = map[string]bool{
	"api":       true,
	"dashboard": true,
	"static":    true,
	"shorten":   true,
	"healthz":   true,
	"admin":     true,
	"login":     true,
	"logout":    true,
	"signup":    true,
	"register":  true,
	"settings":  true,
	"help":      true,
	"support":   true,
	"contact":   true,
	"about":     true,
	"privacy":   true,
	"terms":     true,
}

/*
	====================================================================================================
*/

// GenerateRandomCode generates a random string of the specified length using the defined alphabet.
func GenerateRandomCode(length int) (string, error) {
	size := big.NewInt(int64(len(alphanum))) // Get the size of the alphanum character set
	out := make([]byte, length)              // Create a byte slice to hold the generated code
	for i := range out {
		num, err := rand.Int(rand.Reader, size) // Generate a random index into the alphanum character set
		if err != nil {
			return "", err
		}
		out[i] = alphanum[num.Int64()] // Assign the character at the random index to the output slice
	}
	return string(out), nil
}

/*
aliasPattern validates aliases to ensure they contain only letters (a-z, A-Z),
digits (0-9), underscores (_) or hyphens (-), with a length between 3 and 30 characters.
*/
var aliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,30}$`)

// ValidateAlias checks if the provided alias is valid according to the aliasPattern & reserved list.
func ValidateAlias(alias string) error {
	if !aliasPattern.MatchString(alias) {
		return ErrInvalidAlias
	}
	if reserved[strings.ToLower(alias)] {
		return ErrReservedAlias
	}
	return nil
}
