package main

type API struct {
	config APIConfig
	
}

type APIConfig struct {
	address string //8080 
	db      dbConfig
}

type dbConfig struct {
	dsn string //data source name
}