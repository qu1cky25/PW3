package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

var films = map[string][]string{
	"Комедия":     {"Брилиантовая рука", "Джентельмены удачи", "Люди в черном"},
	"Фантакстика": {"Аватар", "Мстители", "Бегущий по лезвию 2049"},
	"Триллер":     {"Очень странные дела", "Всевидящее око", "Перелом"},
}

var jokes = []string{
	"Разговор двух программистов: \n- Смотри, красивый закат! \n Цветовая гамма FF4500 на фоне 87CEEB. Контраст хороший.",
	"-Доктор я не чувствую боли... \n -Поздравляю вы программист.",
}

var music_by_genre = map[string][]string{
	"Классика": {"Симфония №5 Бетховен", "Соната №14 Бетхвоен"},
	"Поп":      {"Матушка - Татьяна Куртукова", "Само собой - Артур Пирожков"},
	"Рок":      {"We Will Rock You - Queen", "I Want to Break Free"},
}

var merch_catalog = []struct {
	Name        string
	Description string
}{
	{Name: "Футболка с принтом", Description: "Просто фтуболка с принтом, ничего лишнего"},
	{Name: "Шорты черные", Description: "Просто - шорты"},
	{Name: "Кроссы фирменные", Description: "Просто бомба!"},
}

func select_film_by_genre(genres string) string {
	var film = films[genres]
	if len(film) > 0 {
		return film[0]
	}
	return ""
}

func joke() string {
	var index = rand.Intn(len(jokes))
	return jokes[index]
}

func select_music_genre(genre string) string {
	var musics = music_by_genre[strings.Title(strings.ToLower(genre))]
	if len(musics) > 0 {
		return musics[rand.Intn(len(musics))]
	}
	return ""
}

func merch() {
	for _, i := range merch_catalog {
		fmt.Println("Название:", i.Name, "Описание: ", i.Description)
	}
}

func commands(command string) {
	var reader = bufio.NewReader(os.Stdin)
	switch strings.TrimSpace(command) {
	case "/film":
		fmt.Println("Какой жанр хотите выбрать?")
		genre, _ := reader.ReadString('\n')
		genre = strings.TrimSpace(genre)
		rec_film := select_film_by_genre(genre)
		if rec_film != "" {
			fmt.Println("Фильм:", rec_film)
		} else {
			fmt.Println("Фильма нет")
		}
	case "/music":
		fmt.Print("Выберите музыкальный жанр: ")
		music_genre, _ := reader.ReadString('\n')
		music_genre = strings.TrimSpace(music_genre)
		rec_song := select_music_genre(music_genre)
		if rec_song != "" {
			fmt.Println("Песня: ", rec_song)
		} else {
			fmt.Println("Нет песни.")
		}
	case "/joke":
		joker := joke()
		fmt.Println(joker)
	case "/merch":
		merch()
	default:
		fmt.Println("Введите, пожайлуста, верно команду.")
	}
}

func main() {
	fmt.Println("Привет! Я чат-бот Кириешка, я подберу вам фильмы и музыку в зависимости от вашего настроения!")
	Scaner := bufio.NewScanner(os.Stdin)
	for Scaner.Scan() {
		command := Scaner.Text()
		commands(command)
	}
}
