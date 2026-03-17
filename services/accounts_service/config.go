package accounts_service

import (
	"fmt"
	"log"
	"os"
)

// GetConf retrieves the value of the specified environment variable and converts it to the specified type.
// The type T can be any type, but currently supports string, int, and bool.
//
// If the environment variable is not set, the function will log a fatal error and terminate the program.
//
// If the conversion to the specified type fails, the function will log a fatal error and terminate the program.
//
// Parameters:
//   - key: The name of the environment variable to retrieve.
//   - defaultValue: The default value to return if the environment variable is not set.
//
// Returns:
//   - The value of the environment variable converted to the specified type T.
//
// Example usage:
//
//	stringValue := GetConf[string]("MY_STRING_ENV", "development")
//	intValue := GetConf[int]("MY_INT_ENV", 8080)
//	boolValue := GetConf[bool]("MY_BOOL_ENV", true)
func GetConf[T any](key string, defaultValue ...T) T {
	value := os.Getenv(key)
	if value == "" {
		log.Printf("Environment variable %s is not set", key)
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		log.Panicf("Environment variable %s is required", key)
	}
	var result T
	switch any(result).(type) {
	case string:
		return any(value).(T)
	case int:
		var intValue int
		_, err := fmt.Sscanf(value, "%d", &intValue)
		if err != nil {
			log.Fatalf("Error converting %s to int: %v", value, err)
		}
		return any(intValue).(T)
	case bool:
		var boolValue bool
		_, err := fmt.Sscanf(value, "%t", &boolValue)
		if err != nil {
			log.Fatalf("Error converting %s to bool: %v", value, err)
		}
		return any(boolValue).(T)
	default:
		log.Panicf("Unsupported type: %T", result)
	}
	return result
}
