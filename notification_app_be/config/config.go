package config

import middleware "github.com/22MIS0340/notification_app_be/logging_middleware"

type Config struct {
	ClientID     string
	ClientSecret string
	RollNo       string
	Email        string
	Name         string
	AccessCode   string
	MobileNo     string
	GitHubUser   string
	BaseURL      string
}

func Load() *Config {
	middleware.Log("backend", "info", "config", "loading application configuration")
	return &Config{
		ClientID:     "b0218a7e-3596-4e6a-8bd3-5db0fe94428a",
		ClientSecret: "PvzmqDeDWzYUhSHg",
		RollNo:       "22MIS0340",
		Email:        "hariharan.s2022d@vitstudent.ac.in",
		Name:         "Hariharan S",
		AccessCode:   "SfFuWg",
		MobileNo:     "7418758902",
		GitHubUser:   "Hari20032005",
		BaseURL:      "http://4.224.186.213/evaluation-service",
	}
}
