package php_parser

import (
	"reflect"
	"testing"
)

type Result struct {
	ID            int    `json:"id"`
	UserID        int    `json:"user_id"`
	FriendID      int    `json:"friend_id"`
	StatusID      int    `json:"status_id"`
	Direction     string `json:"direction"`
	PersonalPhoto string `json:"personal_photo"`
	Status        Status `json:"status"`
}

type Status struct {
	Def         bool   `json:"def"`
	ID          int    `json:"id"`
	Sort        int    `json:"sort"`
	UserFieldID int    `json:"user_field_id"`
	Value       string `json:"value"`
	XmlID       string `json:"xml_id"`
}

var expectedRes = Result{
	ID:            5,
	UserID:        1,
	FriendID:      10020,
	StatusID:      7,
	Direction:     "outgoing",
	PersonalPhoto: "https://back.test.ru/upload/user/f99/cif51npanyus1ya9am504atopqi60f71/avatar",
	Status: Status{
		Def:         false,
		ID:          7,
		Sort:        500,
		UserFieldID: 14,
		Value:       "Запрос в друзья",
		XmlID:       "request",
	},
}

func TestParsePHPSerialized(t *testing.T) {
	input := `a:7:{s:2:"ID";i:5;s:7:"USER_ID";i:1;s:9:"FRIEND_ID";i:10020;s:9:"STATUS_ID";i:7;s:6:"STATUS";a:6:{s:2:"ID";i:7;s:13:"USER_FIELD_ID";i:14;s:5:"VALUE";s:28:"Запрос в друзья";s:3:"DEF";b:0;s:4:"SORT";i:500;s:6:"XML_ID";s:7:"request";}s:9:"DIRECTION";s:8:"outgoing";s:14:"PERSONAL_PHOTO";s:76:"https://back.test.ru/upload/user/f99/cif51npanyus1ya9am504atopqi60f71/avatar";}`

	var result Result
	err := ParsePHPSerialized(input, &result)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(result, expectedRes) {
		t.Fatalf("\nExpected: %v\nActual: %v\n", expectedRes, result)
	}
}
