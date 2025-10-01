package utils

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

func GenerateSKU(title string) string {
	rand.Seed(time.Now().UnixNano())

	n := title
	if len(title) >= 3 {
		n = title[:3]
	}

	min := 10000
	max := 99999
	randomNumber := rand.Intn(max-min+1) + min

	randomNumberString := strconv.Itoa(randomNumber)

	fmt.Println("Random 5-digit number (string):", randomNumberString)

	return strings.ToUpper(n) + randomNumberString
}
