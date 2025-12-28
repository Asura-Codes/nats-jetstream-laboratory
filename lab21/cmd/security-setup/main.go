package main

import (
	"fmt"
	"os"

	"github.com/nats-io/jwt/v2"
	"github.com/nats-io/nkeys"
)

func main() {
	// 1. Create Operator
	opKP, _ := nkeys.CreateOperator()
	opPub, _ := opKP.PublicKey()
	opClaims := jwt.NewOperatorClaims(opPub)
	opClaims.Name = "LabOperator"
	opJWT, _ := opClaims.Encode(opKP)
	saveFile("operator.jwt", opJWT)

	os.Mkdir("resolver", 0755)

	// 1b. System Account
	sysKP, _ := nkeys.CreateAccount()
	sysPub, _ := sysKP.PublicKey()
	sysClaims := jwt.NewAccountClaims(sysPub)
	sysClaims.Name = "SYS"
	sysJWT, _ := sysClaims.Encode(opKP)
	saveFile(fmt.Sprintf("resolver/%s.jwt", sysPub), sysJWT)

	// 2. PROVIDER Account (Hosts the service)
	provKP, _ := nkeys.CreateAccount()
	provPub, _ := provKP.PublicKey()
	provClaims := jwt.NewAccountClaims(provPub)
	provClaims.Name = "PROVIDER"

	// Export the Service: "weather.get"
	provClaims.Exports.Add(&jwt.Export{
		Name:    "WeatherService",
		Subject: "weather.get",
		Type:    jwt.Service,
	})

	provJWT, _ := provClaims.Encode(opKP)
	saveFile(fmt.Sprintf("resolver/%s.jwt", provPub), provJWT)

	// 3. CONSUMER Account (Uses the service)
	consKP, _ := nkeys.CreateAccount()
	consPub, _ := consKP.PublicKey()
	consClaims := jwt.NewAccountClaims(consPub)
	consClaims.Name = "CONSUMER"

	// Import the Service from PROVIDER
	consClaims.Imports.Add(&jwt.Import{
		Name:    "WeatherService",
		Subject: "weather.get", // Local subject
		Account: provPub,       // Remote account
		Type:    jwt.Service,
		To:      "weather.get", // Mapped to remote subject
	})

	consJWT, _ := consClaims.Encode(opKP)
	saveFile(fmt.Sprintf("resolver/%s.jwt", consPub), consJWT)

	// 4. Create Users
	// Provider User
	pUserKP, _ := nkeys.CreateUser()
	pUserPub, _ := pUserKP.PublicKey()
	pUserSeed, _ := pUserKP.Seed()
	pUserClaims := jwt.NewUserClaims(pUserPub)
	pUserClaims.Name = "WeatherNode"
	pUserJWT, _ := pUserClaims.Encode(provKP)
	saveFile("provider.creds", formatCreds(pUserJWT, string(pUserSeed)))

	// Consumer User
	cUserKP, _ := nkeys.CreateUser()
	cUserPub, _ := cUserKP.PublicKey()
	cUserSeed, _ := cUserKP.Seed()
	cUserClaims := jwt.NewUserClaims(cUserPub)
	cUserClaims.Name = "AppUser"
	cUserJWT, _ := cUserClaims.Encode(consKP)
	saveFile("consumer.creds", formatCreds(cUserJWT, string(cUserSeed)))

	// 5. Server Config
	conf := fmt.Sprintf(`
port: 4222
operator: "/etc/nats/operator.jwt"
system_account: "%s"
resolver: {
    type: full
    dir: "/etc/nats/jwt"
}
`, sysPub)
	saveFile("resolver.conf", conf)

	fmt.Println("Security setup complete.")
	fmt.Printf("Provider Account: %s\n", provPub)
	fmt.Printf("Consumer Account: %s\n", consPub)
}

func saveFile(name, content string) { os.WriteFile(name, []byte(content), 0644) }
func formatCreds(jwt, seed string) string {
	return fmt.Sprintf("-----BEGIN NATS USER JWT-----\n%s\n------END NATS USER JWT------\n\n-----BEGIN USER NKEY SEED-----\n%s\n------END USER NKEY SEED------\n", jwt, seed)
}
