package main

import "fmt"

func main() {
	var cabin_class, origin, destination string
	fmt.Println("****Fare Menu****")

	validOriginEntered := false
	validDestinationEntered := false
	validCabinClass := false
	var originCity, destinationCity City
	var originError, destinationError, cabinClassError error
	var cabinClass CabinClass
	for !validOriginEntered {
		
			fmt.Println("****Enter origin code****")
			fmt.Scanln(&origin)
		
			originCity, originError = getCityFromCode(origin)
		if originError == nil {
			fmt.Println("You've entered " + originCity.cityName)
			validOriginEntered = true
		} else {
			fmt.Println(originError)
		}
	}

	for !validDestinationEntered {
			fmt.Println("****Enter destination code****")
			fmt.Scanln(&destination)
			destinationCity, destinationError = getCityFromCode(destination)
		if destinationError == nil {
			fmt.Println("You've entered " + destinationCity.cityName)
			validDestinationEntered = true
		} else {
			fmt.Println(destinationError)
		}
	}

		for !validCabinClass {
			fmt.Println("****Enter Cabin Class code****")
			fmt.Scanln(&cabin_class)
			cabinClass, cabinClassError = getRateFromCabinClass(cabin_class)
		if cabinClassError == nil {
			fmt.Println("You've entered " + cabinClass.classname)
			validCabinClass = true
			distance := CalculatorDistance(originCity.latitude, originCity.longitude, destinationCity.latitude, destinationCity.longitude)
			fmt.Printf("Distancia:  %f  " , distance)
			fmt.Printf("Precio del vuelo:  %f  " , (distance * (cabinClass.rate/100)))
		} else {
			fmt.Println(cabinClassError)
		}
	}

	
}
