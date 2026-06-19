package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// consts{
const port = ":3333"
const dbUrl = "https://qdgsvauyredpoyfpiekn.supabase.co/rest/v1/devices"

// basically the api key
const anonPublic = `eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzdXBhYmFzZSIsInJlZiI6InFkZ3N2YXV5cmVkcG95ZnBpZWtuIiwicm9sZSI6ImFub24iLCJpYXQiOjE3Nzg4NjgwNjMsImV4cCI6MjA5NDQ0NDA2M30.O1ew-WoA-5VZjG5MF9cyxRbWVv_i2dRcesppi9E-PSc`

// }

type reqArgs struct {
	FileContent string `json:"url"`
	Name        string `json:"name"`
}

func main() {
	fmt.Printf("server started on port: %v\n", port)
	// need good slashes so wont be any hacking to me
	// also i should add a password for the admin side
	http.HandleFunc("/vic", new_vicSide)
	http.HandleFunc("/adm", adminSide)
	http.ListenAndServe(port, nil)
}

// vic things-----------------------------------------------------

func new_vicSide(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	if r.Method == "POST" {
		body, _ := io.ReadAll(r.Body)

		var ra reqArgs

		json.Unmarshal(body, &ra)

		fmt.Fprint(w, victemCheck(ra))
	}
}

// checks i this vic already exists in the db, if not adds it, if yes updates the lastOnline and checks for new files to send to vic
func victemCheck(ra reqArgs) string {
	// return a URL if have a new URL for victam
	bodyOfreq := fmt.Sprintf(`{"name": "%q", "file": %q}`, ra.Name, ra.FileContent)

	// this one has a spesific url because it has a function in the db
	url4VicCheck := `https://qdgsvauyredpoyfpiekn.supabase.co/rest/v1/rpc/sync_device`
	res, err := makeReq2DB("POST", url4VicCheck, bytes.NewBufferString(bodyOfreq))

	if err != nil {
		return fmt.Sprintf(`got an error: %v, the response is: %v`, err, res)
	}
	bodyBytes, _ := io.ReadAll(res.Body)
	body := string(bodyBytes)
	if body == "null" {
		return ""
	}
	return body
}

// admin things-------------------------------------------------
func adminSide(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	if r.Method == "POST" {
		body, _ := io.ReadAll(r.Body)
		var ra reqArgs
		json.Unmarshal(body, &ra)
		fmt.Fprint(w, sendNewMeesege(ra))
	}

	if r.Method == "GET" {
		fmt.Fprint(w, printDB())
	}
}

// sends a file, works for all devices, part of the devices and only one device
func sendNewMeesege(ra reqArgs) string {
	bodyOfreq := fmt.Sprintf(`{"fileContent": "%q"}`, ra.FileContent)

	dbUrl2 := dbUrl

	// for part of the devices and only one device
	if ra.Name != "all" {
		dbUrl2 += fmt.Sprintf(`?name=in.(%q)`, ra.Name)
	}
	resp, err := makeReq2DB("PATCH", dbUrl2, bytes.NewBufferString(bodyOfreq))

	if err != nil {
		return fmt.Sprintf(`got an error: %v, the response is: %v`, err, resp)
	}

	return fmt.Sprintf(`no errors :), the response is: %v, `, resp)

}

// print the db
func printDB() string {
	resp, err := makeReq2DB("GET", dbUrl+"?select=name,lastOnline", nil)
	if err != nil {
		return fmt.Sprintf(`got an error: %v, the response is: %v`, err, resp)
	}
	bodyBytes, _ := io.ReadAll(resp.Body)
	return string(bodyBytes)
}

// make requestes to the databae(includes the api key)
func makeReq2DB(reqMethode string, url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(reqMethode, url, body)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return nil, nil
	}
	req.Header.Add("apikey", anonPublic)
	req.Header.Add("Authorization", "Bearer "+anonPublic)
	req.Header.Add("Content-Type", "application/json")

	client := &http.Client{}
	resp, err2 := client.Do(req)
	defer resp.Body.Close()

	return resp, err2
}
