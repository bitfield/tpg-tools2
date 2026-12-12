package weather

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Conditions struct {
	Summary     string
	Temperature Temperature
}

type Temperature float64

func (t Temperature) Celsius() float64 {
	return float64(t) - 273.15
}

type OWMResponse struct {
	Weather []struct {
		Main string `json:"main"`
	} `json:"weather"`
	Main struct {
		Temp float64 `json:"temp"`
	} `json:"main"`
}

func ParseResponse(data []byte) (Conditions, error) {
	var resp OWMResponse
	err := json.Unmarshal(data, &resp)
	if err != nil {
		return Conditions{}, fmt.Errorf("invalid API response %q: %w", data, err)
	}
	if len(resp.Weather) < 1 {
		return Conditions{}, fmt.Errorf("no Weather element: %q", data)
	}
	cond := Conditions{
		Summary:     resp.Weather[0].Main,
		Temperature: Temperature(resp.Main.Temp),
	}
	return cond, nil
}

type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

func NewClient(apiKey string) *Client {
	return &Client{
		APIKey:     apiKey,
		BaseURL:    "https://api.openweathermap.org",
		HTTPClient: http.DefaultClient,
	}
}

func (c Client) FormatURL(location string) string {
	return fmt.Sprintf("%s/data/2.5/weather?q=%s&appid=%s", c.BaseURL, location, c.APIKey)
}

func (c *Client) GetWeather(location string) (Conditions, error) {
	URL := c.FormatURL(location)
	resp, err := c.HTTPClient.Get(URL)
	if err != nil {
		return Conditions{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Conditions{}, fmt.Errorf("unexpected status %q", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Conditions{}, err
	}
	cond, err := ParseResponse(data)
	if err != nil {
		return Conditions{}, fmt.Errorf("invalid API response %s: %w", data, err)
	}
	return cond, nil
}

func Get(location, key string) (Conditions, error) {
	c := NewClient(key)
	cond, err := c.GetWeather(location)
	if err != nil {
		return Conditions{}, err
	}
	return cond, nil
}

const Usage = `Usage: weather LOCATION

Example: weather London,UK`

func Main() {
	if len(os.Args) < 2 {
		fmt.Println(Usage)
		return
	}
	key := os.Getenv("OPENWEATHERMAP_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "Please set OPENWEATHERMAP_API_KEY.")
		os.Exit(1)
	}
	location := os.Args[1]
	cond, err := Get(location, key)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("%s %.1fºC\n", cond.Summary, cond.Temperature.Celsius())
}
