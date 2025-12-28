package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

func main() {
	opts := mqtt.NewClientOptions().AddBroker("tcp://localhost:1883")
	opts.SetClientID("meter-01")

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatal(token.Error())
	}
	defer client.Disconnect(250)

	fmt.Println("--- MQTT Meter Simulator Started ---")
	fmt.Println("Publishing to MQTT topic 'sensors/temperature'...")

	for i := 1; i <= 10; i++ {
		temp := 20.0 + rand.Float64()*10.0
		payload := fmt.Sprintf("%.2f C", temp)

		// MQTT uses / as separator
		token := client.Publish("sensors/temperature", 0, false, payload)
		token.Wait()

		fmt.Printf("[MQTT PUB] %s\n", payload)
		time.Sleep(500 * time.Millisecond)
	}
}
