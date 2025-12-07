package main

import "fmt"

var firstName string
var lastName string
var email string
var userTickets uint = 50
var conferenceName string = "Go Conference"
var remainingTickets uint = 50
var bookings = make([]string, 0)

func main() {
	greetings()

	type UserData struct {
		firstName   string
		lastName    string
		email       string
		userTickets uint
	}

	for {
		fmt.Println("Enter your first name:")
		fmt.Scan(&firstName)
		fmt.Println("Enter your last name:")
		fmt.Scan(&lastName)
		fmt.Println("Enter your email address:")
		fmt.Scan(&email)
		fmt.Println("Enter number of tickets:")
		fmt.Scan(&userTickets)

		isValidName, isValidEmail, isValidTicket := validateUserInput(firstName, lastName, email, userTickets, remainingTickets)

		if isValidName && isValidEmail && isValidTicket {
			remainingTickets = remainingTickets - userTickets
			bookings = append(bookings, firstName+" "+lastName)

			fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v\n", firstName, lastName, userTickets, email)
			fmt.Printf("%v tickets remaining for %v\n", remainingTickets, conferenceName)

		} else {
			if !isValidName {
				fmt.Println("You Entered Invalid User name ")
			}
			if !isValidEmail {
				fmt.Println("You Entered Invalid Email ")
			}
			if !isValidTicket {
				fmt.Println("You Entered Invalid Count of tickets")
			}
		}
	}

}
func greetings() {
	fmt.Printf("Welcome to the conference ")
	fmt.Printf("booking application\n")
	fmt.Printf("We have total of %v tickets and %v are still available\n", remainingTickets, remainingTickets)
	fmt.Println("Get your tickets here to attend")
}
