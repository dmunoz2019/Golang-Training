package main

import (
	"errors"
	"fmt"
)
	
func getCityFromCode(codeToLookup string) (City, error) {
	for _, item := range cities {
		for item.code == codeToLookup {
			return item, nil
		}
	}
	message := fmt.Sprintf("%s is not a valid city code", codeToLookup)
	return City{"","",-999,-999}, errors.New(message)
}

func getRateFromCabinClass(codeToLookup string) (CabinClass, error) {
	for _ , item :=  range cabinClasses {
		for item.code == codeToLookup {
			return item, nil
		}
	}
	message := fmt.Sprintf("%s is not a valid Cabin Class Code", codeToLookup)
	return CabinClass{"","", -9999}, errors.New(message)
}