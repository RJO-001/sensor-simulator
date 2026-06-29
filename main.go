package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
	"os"
	"log"
)


type Sensor struct {
	Device      string  `json:"device"`
	Temperature float64 `json:"temperature"`
	Humidity    int     `json:"humidity"`
	Status      string  `json:"status"`
}

func getBackendURL() string {

	url := os.Getenv("BACKEND_URL")

	if url == "" {
		url = "http://localhost:8080"
	}

	return url
}

func health(
	w http.ResponseWriter,
	r *http.Request,
){
	w.Write([]byte("simulator running"))
}

func generateSensor(i int) Sensor {

	temperature := 30 + rand.Float64()*8
	humidity := 60 + rand.Intn(20)


	status := "online"


	if temperature > 36 {
		status = "warning"
	}


	return Sensor{

		Device: "factory-sensor-0" + fmt.Sprint(i),

		Temperature: temperature,

		Humidity: humidity,

		Status: status,
	}

}



func sendSensor(sensors []Sensor){


	data, err := json.Marshal(sensors)

	if err != nil {
		return
	}

	resp, err := http.Post(
		getBackendURL()+"/sensor",

		"application/json",

		bytes.NewBuffer(data),

	)


	if err != nil {

		fmt.Println(
			"backend offline",
		)

		return
	}


	defer resp.Body.Close()

}



func main(){


	http.HandleFunc(
		"/",
		health,
	)


	go func(){

		ticker := time.NewTicker(
			500 * time.Millisecond,
		)


		fmt.Println(
			"sensor started",
		)


		for range ticker.C {


			sensors := []Sensor{}


			for i := 0; i < 5; i++ {


				sensor :=
					generateSensor(i+1)


				sensors =
					append(
						sensors,
						sensor,
					)

			}


			sendSensor(
				sensors,
			)

		}


	}()



	port := os.Getenv("PORT")


	if port == "" {
		port = "8080"
	}


	log.Println(
		"simulator port:",
		port,
	)


	http.ListenAndServe(
		":"+port,
		nil,
	)

}