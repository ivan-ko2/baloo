package decrypt

import (
	"os"

	"github.com/your/module/internal/crypto"
)

func FromFile(path string) ([]byte, error) {
	key := os.Getenv("BALOO_KEY")
	if key == "" {
		return nil, ErrMissingKey
	}

	encrypted, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	plaintext, err := crypto.DecryptAES(string(encrypted), key)
	if err != nil {
		return nil, err
	}

	return []byte(plaintext), nil
}

var ErrMissingKey = os.ErrPermission