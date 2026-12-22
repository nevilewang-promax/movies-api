package main

import (
	"fmt"
	"log"

	"movies-api/database"
	//"movies-api/models"
	"movies-api/repository"
)

func main() {
	dbPath := "data/movies.db"

	db, err := database.OpenDb(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	err = database.InitializeSchema(db)
	if err != nil {
		log.Fatal(err)
	}

	genreRepo := repository.NewSqlGenreRepo(db)

	fmt.Println("Genre repository initialized:", genreRepo)
	// 	err = genreRepo.Create(models.Genre{
	// 	Name: "Comedy",
	// })
	// if err != nil {
	// 	log.Fatal(err)
	// }
	genres, _ := genreRepo.List()
	fmt.Println(genres)
	// 	err = genreRepo.Update(models.Genre{
	// 		ID:2,
	// 		Name: "Scifi",

	// 	})
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// err = genreRepo.Delete(999)
	// fmt.Println(err)
	//fmt.Println(res)

}
