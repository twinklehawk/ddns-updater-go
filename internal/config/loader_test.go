package config

import (
	"errors"
	"os"
	"testing"
)

func TestLoadConfigFromFile(t *testing.T) {
	configData := `
ddns:
  domain: example.com
  provider: namecheap
  subdomains:
    - test
    - test2
namecheap:
  password: test-pass
`
	file, err := createConfigFile(configData)
	if err != nil {
		t.Fatalf("failed to create temp config file: %v", err)
	}
	defer func() {
		if err = os.Remove(file); err != nil {
			t.Logf("failed to remove temp file %s: %v", file, err)
		}
	}()

	config, err := LoadConfig(file, nil)
	if err != nil {
		t.Fatalf("unexpected error when reading config file: %v", err)
	}
	if config == nil {
		t.Fatalf("expected non-nil config, received nil")
	}

	if config.DDNS.Domain != "example.com" {
		t.Errorf("expected 'example.com' domain, found %s", config.DDNS.Domain)
	}
	if config.DDNS.Provider != "namecheap" {
		t.Errorf("expected 'namecheap' provider, found %s", config.DDNS.Provider)
	}
	if len := len(config.DDNS.Subdomains); len != 2 {
		t.Errorf("expected 2 subdomains, found %d", len)
	}
	if config.DDNS.Subdomains[0] != "test" {
		t.Errorf("expected 'test' domain, found %s", config.DDNS.Subdomains[0])
	}
	if config.DDNS.Subdomains[1] != "test2" {
		t.Errorf("expected 'test2' subdomain, found %s", config.DDNS.Subdomains[1])
	}
	if config.Namecheap.Password != "test-pass" {
		t.Errorf("expected 'test-pass' namecheap password, found %s", config.Namecheap.Password)
	}
}

func TestLoadConfigEnvOverridesFileValues(t *testing.T) {
	configData := `
ddns:
  domain: example.com
  provider: namecheap
  subdomains:
    - test
    - test2
namecheap:
  password: test-pass
`
	file, err := createConfigFile(configData)
	if err != nil {
		t.Fatalf("failed to create temp config file: %v", err)
	}
	defer func() {
		if err = os.Remove(file); err != nil {
			t.Logf("failed to remove temp file %s: %v", file, err)
		}
	}()

	envkey := "TEST_ENV_KEY"
	t.Setenv(envkey, "test-pass-2")

	envEntries := []EnvConfigEntry{
		{Env: envkey, Handler: func(value string, config *Config) { config.Namecheap.Password = value }},
	}
	config, err := LoadConfig(file, envEntries)
	if err != nil {
		t.Fatalf("unexpected error when reading config file: %v", err)
	}
	if config == nil {
		t.Fatalf("expected non-nil config, received nil")
	}

	if config.Namecheap.Password != "test-pass-2" {
		t.Errorf("expected 'test-pass-2' namecheap password, found %s", config.Namecheap.Password)
	}
}

func TestLoadConfigIPVersionDefaults(t *testing.T) {
	tests := []struct {
		name            string
		ipSettings      string
		expectedSetIPv4 bool
		expectedSetIPv6 bool
	}{
		{name: "not specified", ipSettings: "", expectedSetIPv4: true, expectedSetIPv6: false},
		{name: "ipv4 disabled", ipSettings: "  set-ipv4: false\n", expectedSetIPv4: false, expectedSetIPv6: false},
		{name: "ipv4 enabled", ipSettings: "  set-ipv4: true\n", expectedSetIPv4: true, expectedSetIPv6: false},
		{name: "ipv6 enabled", ipSettings: "  set-ipv6: true\n", expectedSetIPv4: true, expectedSetIPv6: true},
		{
			name:            "ipv4 disabled and ipv6 enabled",
			ipSettings:      "  set-ipv4: false\n  set-ipv6: true\n",
			expectedSetIPv4: false,
			expectedSetIPv6: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			configData := "ddns:\n  domain: example.com\n  provider: porkbun\n" + tc.ipSettings
			file, err := createConfigFile(configData)
			if err != nil {
				t.Fatalf("failed to create temp config file: %v", err)
			}
			defer func() {
				if err = os.Remove(file); err != nil {
					t.Logf("failed to remove temp file %s: %v", file, err)
				}
			}()

			config, err := LoadConfig(file, nil)
			if err != nil {
				t.Fatalf("unexpected error when reading config file: %v", err)
			}

			if config.DDNS.SetIPv4 != tc.expectedSetIPv4 {
				t.Errorf("expected SetIPv4 %t, found %t", tc.expectedSetIPv4, config.DDNS.SetIPv4)
			}
			if config.DDNS.SetIPv6 != tc.expectedSetIPv6 {
				t.Errorf("expected SetIPv6 %t, found %t", tc.expectedSetIPv6, config.DDNS.SetIPv6)
			}
		})
	}
}

func createConfigFile(data string) (string, error) {
	file, err := os.CreateTemp("", "loader-test")
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, file.Close())
	}()

	_, err = file.WriteString(data)
	if err != nil {
		return "", err
	}
	return file.Name(), err
}
