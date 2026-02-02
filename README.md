
# X Like Remover

This is a simple script to automatically unlike tweets on your X profile.






## Features

- Dynamic click timing to act like a human
- Reliable and lightweight
- Easy to use


## Installation

Clone this repo to your computer using

```bash
  git clone https://github.com/raand0/X_Like_Remover
```
Install [playwright library](https://pkg.go.dev/github.com/playwright-community/playwright-go#section-readme)

Add your browser .exe or binary to the script (main.go):
```golang
	browser, err := pw.Chromium.LaunchPersistentContext(userDataDir, 
			playwright.BrowserTypeLaunchPersistentContextOptions{
				ExecutablePath: playwright.String("/usr/bin/brave"), //add the path to your browser executable
				Headless: playwright.Bool(false),
				Args: []string{
					"--disable-blink-features=AutomationControlled",
				},
			})
```
## Usage

Go to the folder and run the script using

```golang
	go run main.go
```

> [!CAUTION]
> I do not guarantee your account safety. It worked for me at this time maybe when you are using the script they have updated their security and block your account.
> Use at your own risk.
