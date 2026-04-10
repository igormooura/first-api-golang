package main

func main() {
	cfg := APIConfig{
		address: ":8080",
		db: dbConfig{}
	}

	api := API{
		config: cfg,
	}
}