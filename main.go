package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Service struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func loadServices(path string) ([]Service, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %q: %w", path, err)
	}

	var services []Service

	if err := json.Unmarshal(data, &services); err != nil {
		return nil, fmt.Errorf("parsing json in %q: %w", path, err)
	}

	return services, nil
}

func isOnline(code int) bool {
	return code >= 200 && code < 400
}

func describeCode(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "ONLINE"
	case code >= 300 && code < 400:
		return "REDIRECT"
	case code >= 400 && code < 500:
		return "CLIENT ERROR"
	case code >= 500:
		return "SERVER ERROR"
	default:
		return "UNKNOWN"
	}
}

func main() {
	services, err := loadServices("services.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)

	}

	fmt.Println("Loading services...")
	for _, service := range services {
		fmt.Printf("Name: %s -> URL: %s -> Online: %t -> Description: %s\n",
			service.Name, service.URL, isOnline(200), describeCode(200))
	}
}
