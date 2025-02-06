package config
import (
    "encoding/json"
    "os"
    "path/filepath"
)
const configFileName = ".gatorconfig.json"
// Config represents the JSON file structure
type Config struct {
    DBURL         string `json:"db_url"`
    CurrentUserName string `json:"current_user_name"`
}
// getConfigFilePath returns the path to the config file
func getConfigFilePath() (string, error) {
    cwd, err := os.Getwd()
    if err != nil {
        return "", err
    }

    return filepath.Join(cwd, configFileName), nil
}
// Read reads the JSON file found at ~/.gatorconfig.json and returns a Config struct
func Read() (*Config, error) {
    configFile, err := getConfigFilePath()
    if err != nil {
        return nil, err
    }

    data, err := os.ReadFile(configFile)
    if err != nil {
        return nil, err
    }

    var config Config
    err = json.Unmarshal(data, &config)
    if err != nil {
        return nil, err
    }

    return &config, nil
}
// write writes the config to the JSON file
func (c *Config) write() error {
    configFile, err := getConfigFilePath()
    if err != nil {
        return err
    }

    data, err := json.MarshalIndent(c, "", "  ")
    if err != nil {
        return err
    }

    err = os.WriteFile(configFile, data, 0644)
    if err != nil {
        return err
    }

    return nil
}
// SetUser sets the current_user_name field and writes the config struct to the JSON file
func (c *Config) SetUser(name string) error {
    configFile, err := getConfigFilePath()
    if err != nil {
        return err
    }

    c.CurrentUserName = name

    data, err := json.MarshalIndent(c, "", "  ")
    if err != nil {
        return err
    }

    err = os.WriteFile(configFile, data, 0644)
    if err != nil {
        return err
    }

    return nil
}


// SetDBURL sets the db_url field and writes the config struct to the JSON file
func (c *Config) SetDBURL(url string) error {
    configFile, err := getConfigFilePath()
    if err != nil {
        return err
    }

    c.DBURL = url

    data, err := json.MarshalIndent(c, "", "  ")
    if err != nil {
        return err
    }

    err = os.WriteFile(configFile, data, 0644)
    if err != nil {
        return err
    }

    return nil
}