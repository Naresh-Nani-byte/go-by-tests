package maps

import (
	"testing"
)
func TestSearch(t *testing.T){
	dictionary := map[string]string{
		"B1618151":"Naresh", 
		"B1618150":"Mohan",
		"R161851": "Mahesh",
		"R210112": "Praveen",
	}

	t.Run("get the value using the key", func(t *testing.T) {
		got := GetSearchVaule(dictionary, "B1618151")
		want := "Naresh"
		assertStrings(t, got, want)
	})

	t.Run("Let's try if the key is in the dictionary or not ", func(t *testing.T) {
		dictionary := Dictionary{"R210112": "Praveen"}
		_, err := dictionary.SearchKeyInDictionary("R21011234")
		if err == nil {
			t.Fatalf("nee an error but got nothing ")
		}
		assertStrings(t, err.Error(), ErrNotFound.Error())
	})

	t.Run("Add New word to dictionary", func(t *testing.T) {
		dictionary := Dictionary{}
		dictionary.AddToDictionary("B161021", "Shiva")
		assertDefination(t, dictionary, "B161021", "Shiva")
	})

	t.Run("Trying to add existing key and value without error", func(t *testing.T) {
		dictionary := Dictionary{"R210112": "Praveen"}
		//fmt.Printf("this is second of the modifying the value")
		err := dictionary.AddToDictionary("R210112", "Praveen")
		// if err == nil{
		// 	fmt.Printf("The word and defination added to dictionary") // need to work on this TODO:
		// }
		assertStrings(t, err.Error(), ErrWordExists.Error())
		assertDefination(t, dictionary, "R210112", "Praveen")

	})
}

func assertDefination(t testing.TB, dictionary Dictionary, word, defination string){
	t.Helper()
	got, err := dictionary.SearchKeyInDictionary(word)
	if err != nil {
		t.Fatalf("There is an issue while writing to the dictionary")
	}
	assertStrings(t, got, defination)
}

func assertStrings(t testing.TB, got, want string){
	t.Helper()

	if got != want {
		t.Errorf("got the %q but want %q", got, want)
	}
}