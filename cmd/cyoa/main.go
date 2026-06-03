package main

import (
	"cyoa/internal/cyoa"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"text/template"
)

func main() {
	port := flag.Int("port", 3000, "the port to start the CYOA web application on")
	file := flag.String("file", "gopher.json", "the Json file with Choose your own adventure story")
	flag.Parse()

	f, err := os.Open(*file)
	if err != nil {
		log.Fatal(err)
	}
	story, err := cyoa.JsonStory(f)
	if err != nil {
		log.Fatal(err)
	}
	tpl := template.Must(template.ParseFiles("templates/story.html"))
	h := cyoa.NewHandler(story,
		tpl,
		cyoa.WithPathFn(cyoa.DefaultPathFn),
	)

	mux := http.NewServeMux()
	mux.Handle("/story/", h)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/story/intro", http.StatusFound)
	})

	fmt.Printf("Starting the server at: %d\n", *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), mux))
}

func DefaultPathFn(r *http.Request) string {
	path := strings.TrimSpace(r.URL.Path)
	if path == "/story" || path == "/story/" {
		path = "/story/intro"
	}
	return path[len("/story/"):]
}
