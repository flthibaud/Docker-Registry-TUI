package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

const apiURL = "http://localhost:5000"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "erreur:", err)
		os.Exit(1)
	}
}

func run() error {
	resp, err := http.Get(apiURL + "/v2/_catalog")

	if err != nil {
		return fmt.Errorf("veuillez vérifiez la connexion avec le registre %w", err)
	}

	defer resp.Body.Close()

	fmt.Printf("Header Authorization : %s \n", resp.Header["Www-Authenticate"])

	if resp.StatusCode != 200 {
		return fmt.Errorf("statut inattendu : %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		return fmt.Errorf("le parsing à échoué : %w", err)
	}

	fmt.Printf("body response %s \n", body)

	return nil
}
