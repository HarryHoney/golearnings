package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// apiKey is the OpenWeatherMap API key. Fill this with your key to get real data.
const apiKey = ""

// fetchWeather performs an HTTP GET for a single city's weather,
// decodes the JSON response, and sends a formatted string to the results channel.
// Parameters:
// - city: city name to query
// - results: channel to send the formatted result or error message
// - wg: wait group used by caller to track goroutine completion
/*
Think of a sync.WaitGroup as a counter that keeps your main program from finishing before all your background workers (goroutines) are done.
In Go, if the main function finishes, the entire program exits immediately—even if you have 100 goroutines still running in the background.
A WaitGroup acts like a "bouncer" at the door, telling the main program, "Wait until all these workers have checked out.

How it Works:
The Three MethodsThe WaitGroup has three simple methods that work together:
1. Add(int): Increments the counter. You call this before you start a goroutine to say, "I'm starting 1 (or N) more task(s)."
2. Done(): Decrements the counter by 1. A worker calls this when they finish.
3. Wait(): This is a blocking call. It pauses the execution of the function (usually main) until the counter hits zero.

Sample Usage:
func worker(id int, wg *sync.WaitGroup) {
    // This runs at the very end of worker()
    defer wg.Done() 

    fmt.Printf("Worker %d starting\n", id)
    
    // Imagine a bug or early return happens here
    if id == 2 {
        return // wg.Done() STILL runs because of defer!
    }

    time.Sleep(time.Second)
    fmt.Printf("Worker %d finished\n", id)
}

func main() {
    var wg sync.WaitGroup

    for i := 1; i <= 3; i++ {
        wg.Add(1) // Increment counter BEFORE starting goroutine
        go worker(i, &wg)
    }

    wg.Wait() // Block here until counter is 0
    fmt.Println("All workers finished!")
}
*/
func fetchWeather(city string, results chan<- string, wg *sync.WaitGroup) {
	// Ensure the wait group counter is decremented when this goroutine finishes.
	defer wg.Done()

	// Build the request URL with city and API key.
	url := fmt.Sprintf("http://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", city, apiKey)

	// Define a local struct that matches the subset of JSON we care about.
	var data struct {
		Main struct {
			Temp float64 `json:"temp"`
		} `json:"main"`
	}

	// Make the HTTP GET request.
	resp, err := http.Get(url)
	if err != nil {
		// Send an error message to the results channel and return early.
		results <- fmt.Sprintf("Error fetching weather data for %s: %v", city, err)
		return
	}
	// Ensure the response body is closed when done.
	defer resp.Body.Close()

	// Decode the JSON response into the local struct.
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		// If decoding fails (e.g., invalid JSON or an API error HTML page), send error message.
		results <- fmt.Sprintf("Error decoding weather data for %s: %v", city, err)
		return
	}

	// Format and send the successful result to the channel.
	results <- fmt.Sprintf("Weather data for %s: %v", city, data)
}

// PrintParallel fetches weather for multiple cities concurrently and prints results.
func PrintParallel() {
	// List of city names to query.
	cities := []string{"New York", "London", "Tokyo"}

	// Create a buffered channel sized to the number of cities so sends never block.
	ch := make(chan string, len(cities))

	// Use a WaitGroup to wait for all goroutines to finish before closing the channel.
	var wg sync.WaitGroup
	wg.Add(len(cities))

	// Launch one goroutine per city.
	for _, city := range cities {
		go fetchWeather(city, ch, &wg)
	}

	// Wait for all fetch goroutines to complete.
	wg.Wait()

	// Close the channel to signal there are no more results.
	close(ch)

	// Read and print all results from the channel.
	for result := range ch {
		fmt.Println(result)
	}
}