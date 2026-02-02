package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
	"math/rand"

	"github.com/playwright-community/playwright-go"
)

func main(){
	run()
}

func run(){
	pw, err := playwright.Run()
	if(err != nil){
		log.Fatalf("couldn't run playwright: %v\n", err)
	}
	defer pw.Stop()

	userDataDir, err := filepath.Abs("./brave_x_profile")
	if err != nil {
		log.Fatalf("Failed to get absolute path: %v\n", err)
	}

	browser, err := pw.Chromium.LaunchPersistentContext(userDataDir, 
			playwright.BrowserTypeLaunchPersistentContextOptions{
				ExecutablePath: playwright.String("/usr/bin/brave"),
				Headless: playwright.Bool(false),
				Args: []string{
					"--disable-blink-features=AutomationControlled",
				},
			})
	if(err != nil){
		log.Fatalf("couldn't launch browser: %v\n", err)
	}
	defer browser.Close()

	page, err := browser.NewPage()
	if(err != nil){
		log.Fatalf("couldn't create a page: %v\n", err)
	}

        fmt.Println("--- ACTION REQUIRED ---")
        fmt.Println("1. Log in to X.")
        fmt.Println("2. Go to your 'Likes' tab.")
        fmt.Println("3. Press ENTER in this terminal to start.")

	_, err = page.Goto("https://x.com/login")
	if(err != nil){
		log.Fatalf("couldn't go to login page: %v\n", err)
	}

	waitForEnter()

	url := page.URL()
	if(!strings.Contains(url, "/likes")){
		fmt.Println("WARNING: You may not be in the likes page.")
		fmt.Printf("Current URL: %v\n", url)
		fmt.Println("Press ENTER if you want to continue anyway.")
		waitForEnter()
	}

	count := 0
	failures := 0
	errors := 0

	for{
		unlike := page.GetByTestId("unlike")
		unlikeButtons, err := unlike.Count()
		if(err != nil){
			fmt.Printf("couldn't count unlike buttons: %v\n", err)
			handleError(&errors, page)
			errors++
			continue
		}

		if(unlikeButtons > 0){
			target := unlike.First()
			err := target.WaitFor(playwright.LocatorWaitForOptions{
				State: playwright.WaitForSelectorStateVisible,
				Timeout: playwright.Float(3000),
			})

			if(err != nil){
				fmt.Println("Timeout waiting for button. Scrolling and retrying...")
				page.Evaluate("window.scrollBy(0, 800)")
				time.Sleep(5 * time.Second)
				failures++
			}else{
				err := target.Click()
				if(err != nil){
					fmt.Printf("couldn't click button: %v\n", err)
					handleError(&errors, page)
					errors++
					continue
				}

				count++
				failures = 0
				errors = 0
				fmt.Printf("Successfully unliked %d posts.\n", count)

				if(count%50 == 0){
					random := (rand.Float64() * 30.0) + 30.0
					fmt.Printf("Taking a break for %.1f seconds...\n", random)
					time.Sleep(time.Duration(random * float64(time.Second)))
				}else{
					random := (rand.Float64() * 2.5) + 2.0
					time.Sleep(time.Duration(random * float64(time.Second)))
				}
			}
		}else{
			fmt.Println("No unlike buttons were found. scrolling...")
			page.Evaluate("window.scrollBy(0, 800)")
			time.Sleep(6 * time.Second)
			failures++
		}

		if(failures > 10){
			fmt.Println("couldn't find any more likes. Finishing up.")
			break
		}

		if(errors > 5){
			fmt.Println("Too many errors. Stopping script.")
			break
		}
	}

	fmt.Printf("Total unliked: %d\n", count)
}

func waitForEnter() {
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')
}

func handleError(errors *int, page playwright.Page) {
	if(*errors > 5){
		fmt.Println("Failed too many times. Exiting...")
		return
	}

	fmt.Println("Reloading page...")
	page.Reload()
	time.Sleep(10 * time.Second)
}
