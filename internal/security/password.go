package security

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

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
