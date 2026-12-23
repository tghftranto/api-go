package unitests

import (
	"api-go/helper"
	"fmt"
	"testing"
)

func TestCreatePassword(t *testing.T) {
	fmt.Println(helper.HashPassword("@Bhasyinsey166"))
}
