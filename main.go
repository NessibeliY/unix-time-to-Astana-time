package main

import (
	"fmt"
	"time"
)

func main() {
	ts := 1770959996.9056852

	sec := int64(ts)
	nsec := int64((ts - float64(sec)) * 1e9)

	t := time.Unix(sec, nsec)

	loc, err := time.LoadLocation("Asia/Almaty")
	if err != nil {
		panic(err)
	}

	astanaTime := t.In(loc)

	fmt.Println("UTC:", t.UTC())
	fmt.Println("Astana:", astanaTime)
}
