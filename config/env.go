package config
import (
	"os"
	"fmt"
	"strconv"
)


func GetString(key, defaultValue string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue
	}
	return value
}


func GetInt(key string, defaultValue int) int {
	value, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue
	}

	valAsInt, err := strconv.Atoi(value)
	if err != nil {
		fmt.Printf("Error converting env variable %s to int: %v\n", key, err)
		return defaultValue
	}
	return valAsInt
}