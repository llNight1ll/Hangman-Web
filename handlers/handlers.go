package handlers

import (
	"Hangman-Web/input"
	"Hangman-Web/lettre"
	"Hangman-Web/mag"
	"Hangman-Web/random"
	"fmt"
	"net/http"
	"strconv"
	"text/template"
)

var data mag.GameStruct

const port = ":3000"

func HandleFunc() {

	//Créer l'arborescence du site et créer le serveur
	http.HandleFunc("/", Home)

	http.HandleFunc("/test", Test)

	http.HandleFunc("/difficulty", Difficulty)

	http.HandleFunc("/skin", Skin)

	http.HandleFunc("/pseudo", Pseudo)

	http.HandleFunc("/play/loose", Loose)

	http.HandleFunc("/play/win", Win)

	http.HandleFunc("/play", Game)

	http.HandleFunc("/rules", Rules)

	http.Handle("/public/", http.StripPrefix("/public/", http.FileServer(http.Dir("./public"))))
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("./src/css/"))))

	fmt.Println("http://localhost:3000 - Server started on port :3000")
	http.ListenAndServe(port, nil)
}

func Loose(w http.ResponseWriter, r *http.Request) {
	var path string

	if data.Skin == "default" {
		path = "src/html/loose2.html"

	}

	if data.Skin == "duckskin" {
		path = "src/html/loose.html"

	}
	template2 := template.Must(template.ParseFiles(path))

	template2.Execute(w, data)
}

func Win(w http.ResponseWriter, r *http.Request) {
	var path string

	if data.Skin == "default" {
		path = "src/html/win2.html"

	}

	if data.Skin == "duckskin" {
		path = "src/html/win.html"

	}
	template2 := template.Must(template.ParseFiles(path))

	template2.Execute(w, data)

}

func Test(w http.ResponseWriter, r *http.Request) {

	renderTemplate(w, "src/html/stick")

}
func Skin(w http.ResponseWriter, r *http.Request) {

	skin := r.FormValue("skin")
	// Mettre à jour la variable de skin
	if len(skin) > 0 {
		data.Skin = skin

		http.Redirect(w, r, "/play", http.StatusSeeOther)
	}
	renderTemplate(w, "src/html/skin")

}

func Pseudo(w http.ResponseWriter, r *http.Request) {
	pseudo := r.FormValue("pseudo")

	if len(pseudo) > 0 {
		// Mettre à jour la variable pseudo

		data.Pseudo = pseudo

		http.Redirect(w, r, "/skin", http.StatusSeeOther)
	}

	renderTemplate(w, "src/html/pseudo")

}

func Difficulty(w http.ResponseWriter, r *http.Request) {

	data1 := mag.GameStruct{ // la variable data prend en compte la struct de jeu

		Attempts: 10,    //nb d'essais
		Win:      false, // Victoire ou défaite
		EndGame:  false, // Fin de la partie

	}
	difficulty := r.FormValue("difficulty")
	// Mettre à jour la variable de difficulté
	if len(difficulty) > 0 {
		data1.Difficulty = difficulty

		//Choisis un mot au hasard
		data2 := random.Random(data1)
		//Choisis les lettres à révéler
		data3 := lettre.Lettre(data2)

		data = data3
		http.Redirect(w, r, "/pseudo", http.StatusSeeOther)
	}
	renderTemplate(w, "src/html/difficulty")

}

func Game(w http.ResponseWriter, r *http.Request) {
	var templatefile string
	//lance le mode default
	if data.Skin == "default" {
		templatefile = "src/html/stick.html"

	}
	//lance le mode canard
	if data.Skin == "duckskin" {
		templatefile = "src/html/play.html"

	}

	template := template.Must(template.ParseFiles(templatefile))

	//récupère la lettre entrée par le joueur
	character := r.FormValue("character")

	if len(character) > 0 {
		//stocke la lettre entrée par le joueur

		letter_submit := []rune(character)
		data.LetterSubmit = letter_submit[0]
		data1 := data
		data = input.Input(data1)

		//affiche les dessins du pendu en fonction de la variable skin
		if data.Skin == "duckskin" {
			data.PathToImage = "../../public/" + data.Skin + strconv.Itoa(data.Attempts) + ".png"
		}
		if data.Skin == "default" {
			data.PathToImage = "../../public/nocorde.png"

		}

	}
	//redirige vers la page de victoire
	if data.EndGame && data.Win {
		http.Redirect(w, r, "/play/win", http.StatusSeeOther)
	}
	//redirige vers la page de défaite

	if data.EndGame && !data.Win {
		http.Redirect(w, r, "/play/loose", http.StatusSeeOther)
	}
	template.Execute(w, data)

}

func Home(w http.ResponseWriter, r *http.Request) { //affiche la page du menu principal
	renderTemplate(w, "src/html/menu_principal")
}

func Rules(w http.ResponseWriter, r *http.Request) { //affiche la page des règles
	renderTemplate(w, "src/html/règles")
}

func renderTemplate(w http.ResponseWriter, tmpl string) { //Parse le fichier html et envoi les informations au client
	t, err := template.ParseFiles("./" + tmpl + ".html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	t.Execute(w, nil)
}
