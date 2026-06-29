package storage

import (
	"encoding/json"
	"expensetracker/internals/model"
	"fmt"
	"os"
)

var NextID = 1
var Trans []model.Transaction

func SaveTransaction() {
	data, err := json.MarshalIndent(Trans, "", " ")

	if err != nil {
		fmt.Printf("failed to marshal data :%s", err)
	}

	err = os.WriteFile("transaction.json", data, 0644)
	if err != nil {
		fmt.Printf("Failed to save the file: %s", err)
	}

	fmt.Print("Transaction saved\n")

}

func LoadTransaction() {
	data, err := os.ReadFile("transaction.json")

	if err != nil {
		fmt.Printf("Failed to read the file: %s", err)
		return
	}
	err = json.Unmarshal(data, &Trans)

	if err != nil {
		fmt.Printf("failed to unmarshal: %s", err)
		return
	}

	//update nextID
	for _, v := range Trans {
		if v.ID >= NextID {
			NextID = v.ID + 1
		}
	}
}

func AddTransaction(t model.Transaction) {
	t.ID = NextID
	NextID++
	Trans = append(Trans, t)
	SaveTransaction()

}

func DeleteTransaction(id int) error {
	for i, t := range Trans {
		if t.ID == id {
			Trans = append(Trans[:i], Trans[i+1:]...)
			SaveTransaction()
			return nil
		}
	}
	return fmt.Errorf("transaction %d not found", id)
}

func GetAllTransaction() []model.Transaction {
	return Trans
}
