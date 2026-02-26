package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var lastPrices CoinGeckoResponse

type CoinGeckoResponse map[string]map[string]float64

type CoinGeckoBitcoinResponse struct {
	Bitcoin struct {
		BRL float64 `json:"brl"`
	} `json:"bitcoin"`
}
func main() {

	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		http.ListenAndServe(":"+port, nil)
	}()
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro carregando .env")
	}
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	fmt.Println("🚀 Crypto bot iniciado...")

	for {
		checkAndSend()
		<-ticker.C
	}
}
func checkAndSend() {
	prices, err := getCryptoPrices()
	if err != nil {
		fmt.Println("Erro ao buscar preços:", err)
		return
	}

	p := message.NewPrinter(language.English)

	message := "💰 Atualização Cripto:\n\n"

	for _, coin := range []string{"bitcoin", "ethereum", "solana"} {

		current := prices[coin]["brl"]
		formatted := p.Sprintf("%.2f", current)

		line := ""

		if lastPrices != nil {
			last := lastPrices[coin]["brl"]
			diff := current - last
			percent := (diff / last) * 100

			diffFormatted := p.Sprintf("%.2f", diff)
			percentFormatted := p.Sprintf("%.2f", percent)

			indicator := "🟢"
			sign := "+"

			if diff < 0 {
				indicator = "🔴"
				sign = ""
			}

			line = fmt.Sprintf(
				"%s: R$ %s (%s %s / %s%%)\n",
				getSymbol(coin),
				formatted,
				indicator,
				sign+diffFormatted,
				sign+percentFormatted,
			)
		} else {
			line = fmt.Sprintf("%s: R$ %s\n", getSymbol(coin), formatted)
		}

		message += line
	}

	lastPrices = prices

	err = sendWhatsApp(message)
	if err != nil {
		fmt.Println("Erro ao enviar:", err)
		return
	}

	fmt.Println("Mensagem enviada!")
}

func getCryptoPrices() (CoinGeckoResponse, error) {
	url := "https://api.coingecko.com/api/v3/simple/price?ids=bitcoin,ethereum,solana&vs_currencies=brl"

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data CoinGeckoResponse
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func getBitcoinPrice() (float64, error) {
	resp, err := http.Get("https://api.coingecko.com/api/v3/simple/price?ids=bitcoin,ethereum,solana&vs_currencies=brl")
	if err != nil {
		fmt.Println("Status Code:", resp.StatusCode)
		return 0, err
	}
	defer resp.Body.Close()

	var data CoinGeckoBitcoinResponse
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		fmt.Println("Status Code:", resp.StatusCode)
		return 0, err
	}

	return data.Bitcoin.BRL, nil
}

func sendWhatsApp(message string) error {
	accountSID := os.Getenv("TWILIO_SID")
	authToken := os.Getenv("TWILIO_AUTH_TOKEN")
	data := url.Values{}
	data.Set("To", "whatsapp:+557491061366")
	data.Set("From", "whatsapp:+14155238886") // sandbox
	data.Set("Body", message)

	req, err := http.NewRequest(
		"POST",
		fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json", accountSID),
		strings.NewReader(data.Encode()),
	)
	if err != nil {
		return err
	}

	req.SetBasicAuth(accountSID, authToken)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Status Code:", resp.StatusCode)
		return err
	}

	defer resp.Body.Close()

	return nil
}

func getSymbol(coin string) string {
	switch coin {
	case "bitcoin":
		return "BTC"
	case "ethereum":
		return "ETH"
	case "solana":
		return "SOL"
	default:
		return coin
	}
}