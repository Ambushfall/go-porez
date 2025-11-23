package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func try_robo_Login(email string, password string) (success bool, response UpitStanja, err error) {
	var hasGotData bool
	browser := startNativeOrPORT()
	// startMonitor(browser)
	defer browser.MustClose()
	router := browser.HijackRequests()
	defer router.MustStop()
	done := make(chan bool, 1)
	var rez UpitStanja
	router.MustAdd("https://prijava.eid.gov.rs/oauth2/userinfo", func(ctx *rod.Hijack) {
		_ = ctx.LoadResponse(http.DefaultClient, true)
		p := ctx.Response.Body()

		if (len(p) > 5) && (!hasGotData) {
			if len(ctx.Request.Header("Authorization")) > 5 {
				hasGotData = true
			}

			parseJSONString(p, &jsonRes)
			upitData.Pib = jsonRes.HTTPSchemaIDRsClaimsUmcn
			responseBody, err := JSONPostHeader(requestURL, &upitData, map[string]string{
				"Content-Type":  "application/json",
				"authorization": ctx.Request.Header("Authorization"),
			})
			if err != nil {
				log.Fatal(err)
			}
			parseJSONString(responseBody, &upitStanja)
			// fmt.Println(responseBody)
			// handler(ctx)
			rez = upitStanja
			go worker(done)
		}
	})

	go router.Run()

	page :=
		browser.MustPage("https://lpa.gov.rs/jisportal/homepage") // .MustWait(`() => document.title === "hi"`)

	fmt.Println("done")

	page.MustElement("div.sistem-login> a").MustClick()
	page.MustElement("#username1").MustClick().MustInput(email)
	page.MustElement("#password1").MustClick().MustInput(password)
	page.MustElement("#aetButtonUP1").MustClick()
	<-done
	return true, rez, err
}

func instantiateBrowser(u string) *rod.Browser {
	return rod.New().
		ControlURL(u).
		// SlowMotion(1 * time.Second).
		// Trace(true).
		MustConnect()

}

func startMonitor(browser *rod.Browser) {
	launcher.Open(browser.ServeMonitor(""))
}

func startNativeOrPORT() *rod.Browser {
	u, err := launcher.ResolveURL("")

	if err == nil {
		return instantiateBrowser(u)
	} else {
		path, exists := launcher.LookPath()

		if exists {
			u, err := launcher.New().
				Bin(path).
				Headless(false).
				Devtools(false).
				Launch()

			if err == nil {
				return instantiateBrowser(u)
			} else {
				return rod.New().MustConnect()
			}
		} else {
			return rod.New().MustConnect()
		}

	}
}
