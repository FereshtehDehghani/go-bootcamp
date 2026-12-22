package configloader

import (
	"log"
	"os"
	"strconv"
)


type Config struct{
	port string
	dbURL string
	debugMode bool
	maxConnections int

}

func main(){


	// for _, e := range os.Environ() {
    //     pair := strings.SplitN(e, "=", 2)

    //     fmt.Println(pair[0])
    // }

	port:=os.Getenv("APP_PORT")
	convertedPort,err:=strconv.Atoi(port)

	if err !=nil{
		log.Fatalf("Error: Port is not valid")

	}else if convertedPort < 1 || convertedPort>65535 {
		log.Fatalf("Error: Port is not valid")
	}

	dbURL:=os.Getenv("DB_URL")
}
