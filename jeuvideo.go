package main

import (
	"fmt"
	"slices"
)

// JeuVideo représente un jeu vidéo avec ses caractéristiques
type JeuVideo struct {
	titre       string
	genre       string
	plateformes []string
	note        int
}

// UpdateNote met à jour la note du jeu vidéo
func (j *JeuVideo) UpdateNote(nouvelleNote int) {
	if nouvelleNote == j.note {
		fmt.Printf("La note est déjà de %d/20\n", j.note)
		return
	}
	
	if nouvelleNote < 0 || nouvelleNote > 20 {
		fmt.Println("Note invalide")
		return
	}
	
	j.note = nouvelleNote
}

// AddPlateforme ajoute une plateforme si elle n'existe pas déjà
func (j *JeuVideo) AddPlateforme(plateforme string) {
	if slices.Contains(j.plateformes, plateforme) {
		fmt.Println("Déjà disponible sur la plateforme")
		return
	}
	
	j.plateformes = append(j.plateformes, plateforme)
}

// Afficher affiche toutes les informations du jeu
func (j *JeuVideo) Afficher() {
	fmt.Printf("Titre : %s\n", j.titre)
	fmt.Printf("Genre : %s\n", j.genre)
	fmt.Printf("Note : %d/20\n", j.note)
	fmt.Println("Plateformes :")
	for _, plateforme := range j.plateformes {
		fmt.Printf("- %s\n", plateforme)
	}
}

func main() {
	// Création du jeu vidéo Elden Ring
	j1 := JeuVideo{
		titre:       "Elden Ring",
		genre:       "RPG",
		plateformes: []string{"PC", "PS5", "Xbox"},
		note:        18,
	}
	
	// Tests selon l'exemple fourni
	j1.UpdateNote(19)
	j1.UpdateNote(19) // "La note est déjà de 19/20"
	j1.UpdateNote(25) // "Note invalide"
	j1.AddPlateforme("Switch")
	j1.AddPlateforme("PC") // "Déjà disponible sur la plateforme"
	j1.Afficher()
}