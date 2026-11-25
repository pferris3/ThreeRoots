package main

//PACKAGE HAS TO BE MAIN TO COMPILE .EXE FILE
import (
	"database/sql"
	"fmt"

	"time"

	_ "github.com/go-sql-driver/mysql"
)

// WORKS
// MOVE VARIABLE TO CONFIG FILE
func connect(username, password, databaseName string) {
	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s", username, password, databaseName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		panic(err.Error())
	}
	fmt.Println("Connected to MySQL!")

}

//call static methods as 'package.function'

// Object (struct)
// then
// DAL (methods)

type Customer struct {
	id      int
	name    string
	address string
	city    string
	state   string
	zip     int
	phone   string
	email   string
}

//CUST DAL
//put init as create function with DAL???

// CUST functions, initializer function
func custInit(newId int, newAddress string, newCity string, newState string, newZip int, newName string,
	newPhone string, newEmail string) *Customer {

	var newCust Customer
	newCust.id = newId
	newCust.name = newName
	newCust.address = newAddress
	newCust.city = newCity
	newCust.state = newState
	newCust.zip = newZip
	newCust.phone = newPhone
	newCust.email = newEmail

	return &newCust
}

type Plant struct {
	id      int
	species string
}

// PLANT DAL
// put init as create function with DAL???
func plantInit(newId int, newSpecies string) *Plant {
	var newPlant Plant
	newPlant.id = newId
	newPlant.species = newSpecies

	return &newPlant
}

func main() {

	myAppointment := appointmentInit(101, time.Date(2026, time.September, 28, 15, 30, 0, 0, time.UTC), true)
	fmt.Println("Appointment Customer ID: ", myAppointment.custID)
	fmt.Println("Appointment Time: ", formatTime(myAppointment.apptTime))
	fmt.Println("First Visit: ", myAppointment.firstVisit)
}

type CustPlant struct {
	custID          int
	plantID         int
	quan            int
	bug_treat       bool
	water_freq_days int
	wetness         int
	fertilizer      bool
	repotting       bool
}

func custPlantInit(newCustID int, newPlantID int, newQuan int, newBugTreat bool,
	newWaterFreqDays int, newWetness int, newFertilizer bool, newRepotting bool) *CustPlant {
	var newCustPlant CustPlant
	newCustPlant.custID = newCustID
	newCustPlant.plantID = newPlantID
	newCustPlant.quan = newQuan
	newCustPlant.bug_treat = newBugTreat
	newCustPlant.water_freq_days = newWaterFreqDays
	newCustPlant.wetness = newWetness
	newCustPlant.fertilizer = newFertilizer
	newCustPlant.repotting = newRepotting

	return &newCustPlant
}

//CUSTPLANT DAL

type Appointment struct {
	custID     int
	apptTime   time.Time
	firstVisit bool
}

func appointmentInit(newCustID int, newApptTime time.Time, newFirstVisit bool) *Appointment {
	var newAppointment Appointment
	newAppointment.custID = newCustID
	newAppointment.apptTime = newApptTime
	newAppointment.firstVisit = newFirstVisit

	return &newAppointment
}

// Need some format functions for Appointment time display
func formatTime(t time.Time) string {
	return t.Format("01/02/2006 03:04 PM")
}

//

// queryDatabase runs a parameterized query and returns its rows to the caller.
// Placeholder syntax depends on the SQL driver; MySQL uses ? placeholders.
// Example: queryDatabase(db, "SELECT id, name FROM customer WHERE id = ?", customerID)
func queryDatabase(db *sql.DB, query string, args ...any) (*sql.Rows, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query database: %w", err)
	}

	return rows, nil
}
