package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/nats-io/jwt/v2"
	"github.com/nats-io/nkeys"
)

func main() {
	// 1. Create Operator (Root of Trust)
	opKP, _ := nkeys.CreateOperator()
	opPub, _ := opKP.PublicKey()

	opClaims := jwt.NewOperatorClaims(opPub)
	opClaims.Name = "LabOperator"
	opClaims.Expires = time.Now().Add(time.Hour * 24 * 365).Unix() // 1 Year

	opJWT, err := opClaims.Encode(opKP)
	if err != nil {
		log.Fatal(err)
	}

	saveFile("operator.jwt", opJWT)
	fmt.Println("Generated Operator: LabOperator")

	// Create resolver directory
	os.Mkdir("resolver", 0755)

	// 1b. Create System Account
	sysKP, _ := nkeys.CreateAccount()
	sysPub, _ := sysKP.PublicKey()
	sysClaims := jwt.NewAccountClaims(sysPub)
	sysClaims.Name = "SYS"
	sysJWT, _ := sysClaims.Encode(opKP)
	saveFile(fmt.Sprintf("resolver/%s.jwt", sysPub), sysJWT)

	// 2. Create Dev Account
	acctKP, _ := nkeys.CreateAccount()
	acctPub, _ := acctKP.PublicKey()

	acctClaims := jwt.NewAccountClaims(acctPub)
	acctClaims.Name = "DevAccount"

	acctJWT, err := acctClaims.Encode(opKP) // Signed by Operator
	if err != nil {
		log.Fatal(err)
	}

	// Save as {PublicKey}.jwt for DIR resolver
	saveFile(fmt.Sprintf("resolver/%s.jwt", acctPub), acctJWT)
	fmt.Printf("Generated Account:  DevAccount (ID: %s)\n", acctPub)

	// Write dynamic config
	confContent := fmt.Sprintf(`
port: 4222
operator: "/etc/nats/operator.jwt"
system_account: "%s"
resolver: {
    type: full
    dir: "/etc/nats/jwt"
    allow_delete: false
    interval: "2m"
}
`, sysPub)
	saveFile("resolver.conf", confContent)

	// 3. Create User (Signed by Account)
	userKP, _ := nkeys.CreateUser()
	userPub, _ := userKP.PublicKey()
	userSeed, _ := userKP.Seed()

	userClaims := jwt.NewUserClaims(userPub)
	userClaims.Name = "Alice"
	userClaims.Permissions.Pub.Allow = []string{"chat.>"}
	userClaims.Permissions.Sub.Allow = []string{"chat.>"}

	userJWT, err := userClaims.Encode(acctKP) // Signed by Account
	if err != nil {
		log.Fatal(err)
	}

	// 4. Create Creds File (User JWT + User Private Seed)
	// This is what the client app loads.
	credsContent := fmt.Sprintf(`
-----BEGIN NATS USER JWT-----
%s
------END NATS USER JWT------

-----BEGIN USER NKEY SEED-----
%s
------END USER NKEY SEED------
`, userJWT, string(userSeed))

	saveFile("user.creds", credsContent)
	fmt.Println("Generated User:     Alice (Signed by DevAccount)")
	fmt.Println("Saved 'user.creds' for authentication.")
}

func saveFile(name, content string) {
	os.WriteFile(name, []byte(content), 0644)
}
