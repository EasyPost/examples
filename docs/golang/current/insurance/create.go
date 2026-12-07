package example

import (
	"fmt"

	"github.com/EasyPost/easypost-go/v6"
)

func create() {
	client := easypost.New("EASYPOST_API_KEY")

	toAddress := &easypost.Address{ID: "adr_..."}
	fromAddress := &easypost.Address{ID: "adr_..."}

	insurance, _ := client.CreateInsurance(
		&easypost.Insurance{
			ToAddress:    toAddress,
			FromAddress:  fromAddress,
			Reference:    "InsuranceRef1",
			Carrier:      "USPS",
			TrackingCode: "9400110898825022579493",
			Amount:       "100.00",
		},
	)

	fmt.Println(insurance)
}
