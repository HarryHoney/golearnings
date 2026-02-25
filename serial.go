package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// fetchWeatherSerial performs a single blocking HTTP request for the provided city
// and returns a formatted string representing either the decoded data or an error.
func fetchWeatherSerial(city string) string {
	// Build the OpenWeatherMap API URL using the global apiKey constant.
	url := fmt.Sprintf("http://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", city, apiKey)

	// Local struct matching the JSON subset we care about (main.temp).
	var data struct {
		Main struct {
			Temp float64 `json:"temp"`
		} `json:"main"`
	}

	// Perform the HTTP GET request.
	resp, err := http.Get(url)
	if err != nil {
		// Return an error string instead of panicking; caller prints it.
		return fmt.Sprintf("Error fetching weather data for %s: %v", city, err)
	}
	// Ensure response body is closed when function returns.
	/*
	When you make an HTTP request, the operating system opens a file descriptor (a socket) to handle the data stream.
	Operating systems have a "hard limit" on how many file descriptors a single process can have open at once.
    
	The Risk: If you make thousands of requests without closing the bodies, you will eventually hit that limit,
	and your application will crash with a "too many open files" error.

	Go’s net/http package tries to be efficient by reusing TCP connections (Keep-Alive).
    The Mechanism: To reuse a connection, Go needs to know that the previous request is completely finished.

	The Catch: If you don't close the body, the standard library assumes the connection is still "in use" or has unread data.
	It won't return that connection to the idle pool, forcing the client to create a brand-new TCP connection for the next request.
	This adds significant latency and overhead.

	Why use defer?
	The defer keyword ensures that the closure happens no matter how the function exits.
	Whether the function finishes normally, hits a return early due to an error, or even panics, the Close() method will be called.

	The Proper Pattern
	While it seems simple, there is a "gotcha": you should only defer the close if the response is not nil.
	*/
	defer resp.Body.Close()

	/*
	Blocking and unblocking concepts:
	1. The "Unblocking" Moment
	When http.Get() finishes, it means the server sent back the Status Code (e.g., 200 OK) and the HTTP Headers.
	The network socket is now open, and the data (the Body) is sitting in a buffer or still traveling over the wire.

	2. The defer Registration
	Immediately after http.Get() returns, your goroutine moves to the next line:

	Go
	defer resp.Body.Close()
	This line does not block.

	It simply tells the Go runtime: "Hey, right before this current function exits, please remember to run resp.Body.Close()."
	It takes nanoseconds to register this instruction.

	3. Reading the Stream
	The goroutine then moves to the next lines of code where you actually read the data:

	Go
	body, err := io.ReadAll(resp.Body) // THIS is where the waiting happens.
	This is the second blocking point. json.NewDecoder(resp.Body).Decode(&data) (or any reader) will "pull" data from the stream.
	If the server is slow at sending the body, your goroutine will pause here until the entire body is downloaded or the connection times out.
	*/
	// Decode response JSON into the local struct.
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { // THIS is where the waiting happens.
		// API may return HTML or an error object; handle decode errors gracefully.
		return fmt.Sprintf("Error decoding weather data for %s: %v", city, err)
	}

	// Format and return the successful result string.
	return fmt.Sprintf("Weather data for %s: %v", city, data)
}

// PrintSerial fetches weather for a list of cities one-by-one and prints results.
func PrintSerial() {
	// Define the cities to query.
	cities := []string{"New York", "London", "Tokyo"}

	// Loop over cities, fetch serially, and print each result.
	for _, city := range cities {
		weatherData := fetchWeatherSerial(city)
		fmt.Println(weatherData)
	}
}