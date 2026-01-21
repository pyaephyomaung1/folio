package utils



import (
	"github.com/aidarkhanov/nanoid"
)

type IdGenConfig struct {
	Alphabet string
	Size     int
}

var configs = map[string]IdGenConfig{
	"author":      	{Alphabet: "0123456789abcdefghijklmnopqrstuvwxyz", Size: 10},
	"book":       	{Alphabet: "0123456789abcdefghijklmnopqrstuvwxyz", Size: 10},
	"category":    	{Alphabet: "0123456789abcdefghijklmnopqrstuvwxyz", Size: 10},
	"article":     	{Alphabet: "0123456789abcdefghijklmnopqrstuvwxyz", Size: 10},
}

func GenerateAuthorID() (string, error) {
	return nanoid.Generate(configs["author"].Alphabet, configs["author"].Size)
}

func GenerateBookID() (string, error) {
	return nanoid.Generate(configs["book"].Alphabet, configs["book"].Size)
}

func GenerateCategoryID() (string, error) {
	return nanoid.Generate(configs["category"].Alphabet, configs["category"].Size)
}
func GenerateArticleID() (string, error) {
	return nanoid.Generate(configs["article"].Alphabet, configs["article"].Size)
}
