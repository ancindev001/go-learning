package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

type Sex int

const (
	MALE Sex = iota
	FEMALE
)

type AppConfig struct {
	FileName string
}

type User struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
	Sex  Sex    `json:"sex"`
}

func InputUser(users []User) User {

	var user User
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Printf("Masukkan nama: ")
	if scanner.Scan() {
		user.Name = strings.TrimSpace(scanner.Text())
	}
	fmt.Printf("Masukkan kota: ")
	if scanner.Scan() {
		user.City = strings.TrimSpace(scanner.Text())
	}

	fmt.Println("0. Laki - laki")
	fmt.Println("1. Perempuan")
	fmt.Printf("Masukkan jenis kelamin 0/1: ")
	if scanner.Scan() {
		res, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil {
			fmt.Println("Error masukkan angka")
		}

		switch res {
		case 0:
			user.Sex = MALE
		case 1:
			user.Sex = FEMALE
		}

	}
	return user

}

func SaveToFile(appconfig *AppConfig, users []User) {
	encode, err := json.Marshal(users)
	if err != nil {
		log.Fatalf("Error: %v", err.Error())
	}

	os.WriteFile(appconfig.FileName, encode, os.FileMode(os.O_WRONLY))
}

func LoadUserData(appconfig *AppConfig) []User {
	res, err := os.ReadFile(appconfig.FileName)
	if err != nil {
		log.Fatal(err)
	}

	if len(res) == 0 {
		return []User{}
	}

	var users []User

	if err := json.Unmarshal(res, &users); err != nil {
		log.Fatal(err)
	}

	return users
}

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("clear")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	if err := cmd.Run(); err != nil {
		fmt.Println(err)
	}
}

func main() {

	appconfig := &AppConfig{
		FileName: "users.json",
	}

	_, err := os.Stat(appconfig.FileName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			os.Create(appconfig.FileName)
		}
	}

	clearScreen()
	for {

		var users []User
		users = append(users, LoadUserData(appconfig)...)

		scanner := bufio.NewScanner(os.Stdin)
		fmt.Println("===== Menu utama =====")
		fmt.Println("1. tampilkan users")
		fmt.Println("2. tambah user")
		fmt.Println("0. keluar")

		fmt.Printf("Input pilihan: ")

		if scanner.Scan() {
			txt := strings.TrimSpace(scanner.Text())
			switch txt {
			case "1":
				totalUser := len(users)
				if totalUser == 0 {
					fmt.Println("Data user kosong")
				} else {

					for i, user := range users {
						fmt.Printf("%d. %s\n", i+1, user.Name)
					}

					fmt.Printf("\nTotal user: %d\n", totalUser)

				}
			case "2":
				user := InputUser(users)
				users = append(users, user)
				SaveToFile(appconfig, users)
			default:
				os.Exit(0)
			}

		}

	}
}
