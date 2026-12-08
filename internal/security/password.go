package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// настройка соли
const (
	memory      = 64 * 1024 //64 мб памяти в киб
	iterations  = 3         // 3 раза
	parallelism = 4         // 4 потока
	saltLenght  = 16        // длина соли в байтах
	keyLenght   = 32        // длина хэша в байтах
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLenght) // выделение памяти байтов под слайс, изначально заполнено нулями

	// генерируем соль 16 байтов
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// считем хэш
	hash := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, keyLenght)

	// кодируем в base64 string
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// формат хэша РНС
	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, memory, iterations, parallelism, b64Salt, b64Hash)

	return encodedHash, nil

}

func VerifyPassword(password, encodedHash string) (bool, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false, errors.New("неверный формат хэша")
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return false, err
	}
	if version != argon2.Version {
		return false, errors.New("несовместимая версия argon2")
	}

	var m, t uint32
	var p uint8

	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}

	decodedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	comprasionHash := argon2.IDKey([]byte(password), salt, t, m, p, uint32(len(decodedHash)))

	if subtle.ConstantTimeCompare(decodedHash, comprasionHash) == 1 {
		return true, nil
	}
	return false, nil
}
