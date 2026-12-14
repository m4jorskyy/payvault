package main

import (
	"errors"
	"fmt"
	"payvault/internal/transfer"
	"payvault/internal/wallet"
)

func main() {
	store := wallet.NewMemoryStore()
	transfers := transfer.NewService(store)

	err := store.CreateWallet("1", 10000)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = store.CreateWallet("2", 20000)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = transfers.Transfer("2", "1", 20000)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = transfers.Transfer("2", "1", 100)
	if err != nil {
		if errors.Is(err, wallet.ErrInsufficientFunds) {
			fmt.Println("error insufficient funds: ", err)
			return
		}

		fmt.Println(err)
		return
	}

}
