package main

import (
	"fmt"
	"payvault/internal/transfer"
	"payvault/internal/wallet"
)

func main() {
	store := wallet.NewMemoryStore()
	transfers := transfer.NewService(store)

	err1 := store.CreateWallet("1", 10000)
	if err1 != nil {
		fmt.Println(err1)
		return
	}

	err2 := store.CreateWallet("2", 20000)
	if err2 != nil {
		fmt.Println(err2)
		return
	}

	errT1 := transfers.Transfer("2", "1", 20000)
	if errT1 != nil {
		fmt.Println(errT1)
		return
	}

	errT2 := transfers.Transfer("2", "1", 100)
	if errT2 != nil {
		fmt.Println(errT2)
		return
	}

}
