package maps

import "errors"


type dictionary map[string]string
type Dictionary map[string]string
var (
	ErrNotFound   = errors.New("could not find the word you were looking for")
	ErrWordExists = errors.New("cannot add word because it already exists")
)


func GetSearchVaule(d dictionary, key string) string { 
	return d[key]
}

func (d Dictionary) SearchKeyInDictionary(key string) (string, error) {
	defination, ok := d[key]
	if !ok{
		return "", ErrNotFound
	}
	return defination, nil
}

func (d Dictionary) AddToDictionary(word, defination string) error{
	_, err := d.SearchKeyInDictionary(word)

	switch err {
	case ErrNotFound:
		d[word] = defination
	case nil:
		return ErrWordExists
	default:
		return err
	}
	return  nil
}