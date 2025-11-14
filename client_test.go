package go_librelinkup

import (
	"fmt"
	"testing"
)

func TestGetAccountID(t *testing.T) {

	d := "bf3715d2-00db-11f0-be63-c2d14627a051"
	a := getAccountID(d)
	fmt.Println(a)
}
