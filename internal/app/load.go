package app

import (
	"github.com/Pavel26/scaner_2.0/internal/domain"
	"os"
	"strings"
)

func LoadConfig(exchange []string) map[string]domain.APIKeys {
	result := make(map[string]domain.APIKeys)

	for _, ex := range exchange {
		upper := strings.ToUpper(ex)

		apiKey := os.Getenv(upper + "_API_KEY")
		secretKey := os.Getenv(upper + "_SECRET_KEY")

		result[ex] = domain.APIKeys{
			APIKey: apiKey,
			Secret: secretKey,
		}
	}
	return result
}
