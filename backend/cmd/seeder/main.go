package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const baseURL = "http://localhost:8080/api/v1"

func main() {
	// Wait for server to start
	waitForServer()

	// 1. Create Dealer
	dealerID := createDealer()
	fmt.Printf("✅ Dealer Created: %s\n", dealerID)

	// 2. Create Mechanic
	mechanicID := createMechanic(dealerID)
	fmt.Printf("✅ Mechanic Created: %s\n", mechanicID)

	// 3. Create Vehicle
	vehicleID := createVehicle(dealerID)
	fmt.Printf("✅ Vehicle Created: %s\n", vehicleID)

	// 4. Create Service Record (Initial)
	createServiceRecord(vehicleID, mechanicID, dealerID, 10000, "routine", "Initial Service")
	fmt.Printf("✅ Service Record 1 Created (10,000 km)\n")

	// 5. Verify Vehicle Health Status
	verifyVehicleHealth(vehicleID, "healthy")
	fmt.Printf("✅ Vehicle Health Verified: healthy\n")

	// 6. Try to create Invalid Service Record (Odometer Rollback)
	if err := createServiceRecordExpectError(vehicleID, mechanicID, dealerID, 5000); err != nil {
		log.Fatalf("❌ Odometer rollback validation failed (API allowed invalid data): %v", err)
	}
	fmt.Printf("✅ Odometer Rollback Prevented (Input: 5,000 km, Previous: 10,000 km)\n")

	// 7. Create Another Service Record
	createServiceRecord(vehicleID, mechanicID, dealerID, 15000, "repair", "Brake Check")
	fmt.Printf("✅ Service Record 2 Created (15,000 km)\n")

	// 8. Dashboard Stats
	checkDashboard()
	fmt.Printf("✅ Dashboard Stats Verified\n")

	fmt.Println("\n🎉 ALL TESTS PASSED SUCCESSFULLY!")
}

func waitForServer() {
	for i := 0; i < 30; i++ {
		resp, err := http.Get("http://localhost:8080/health")
		if err == nil && resp.StatusCode == 200 {
			return
		}
		time.Sleep(1 * time.Second)
		fmt.Println("Waiting for server...")
	}
	log.Fatal("Server failed to start")
}

func createDealer() string {
	payload := map[string]interface{}{
		"name":    "Bengkel Pusat Jakarta",
		"address": "Jl. Sudirman No. 1",
		"phone":   "021-1234567",
		"email":   "pusat@bengkel.com",
	}
	res := request("POST", "/dealers", payload)
	return res["data"].(map[string]interface{})["id"].(string)
}

func createMechanic(dealerID string) string {
	payload := map[string]interface{}{
		"dealer_id":      dealerID,
		"name":           "Budi Montir",
		"phone":          "081234567890",
		"specialization": "General",
	}
	res := request("POST", "/mechanics", payload)
	return res["data"].(map[string]interface{})["id"].(string)
}

func createVehicle(dealerID string) string {
	// Generate random plate to avoid conflict on repeated runs
	plate := fmt.Sprintf("B %d KEY", time.Now().Unix()%10000)
	payload := map[string]interface{}{
		"dealer_id":    dealerID,
		"plate_number": plate,
		"brand":        "Toyota",
		"model":        "Avanza",
		"year":         2022,
		"color":        "Black",
		"vin":          uuid.New().String(),
	}
	res := request("POST", "/vehicles", payload)
	return res["data"].(map[string]interface{})["id"].(string)
}

func createServiceRecord(vehicleID, mechanicID, dealerID string, odo int, sType, desc string) {
	payload := map[string]interface{}{
		"vehicle_id":   vehicleID,
		"mechanic_id":  mechanicID,
		"dealer_id":    dealerID,
		"odometer":     odo,
		"service_type": sType,
		"description":  desc,
		"service_date": time.Now().Format("2006-01-02"),
		"cost":         150000,
	}
	request("POST", "/service-records", payload)
}

func createServiceRecordExpectError(vehicleID, mechanicID, dealerID string, odo int) error {
	payload := map[string]interface{}{
		"vehicle_id":   vehicleID,
		"mechanic_id":  mechanicID,
		"dealer_id":    dealerID,
		"odometer":     odo,
		"service_type": "routine",
		"service_date": time.Now().Format("2006-01-02"),
	}
	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", baseURL+"/service-records", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 400 {
		return fmt.Errorf("expected error, got %d", resp.StatusCode)
	}
	return nil
}

func verifyVehicleHealth(vehicleID, expected string) {
	res := request("GET", "/vehicles/"+vehicleID, nil)
	health := res["data"].(map[string]interface{})["health_status"].(string)
	if health != expected {
		log.Fatalf("Expected health %s, got %s", expected, health)
	}
}

func checkDashboard() {
	request("GET", "/dashboard/stats", nil)
}

func request(method, endpoint string, payload interface{}) map[string]interface{} {
	var body io.Reader
	if payload != nil {
		jsonData, _ := json.Marshal(payload)
		body = bytes.NewBuffer(jsonData)
	}

	req, _ := http.NewRequest(method, baseURL+endpoint, body)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		log.Fatalf("API Error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		log.Fatalf("Failed to decode response: %v", err)
	}
	return result
}
