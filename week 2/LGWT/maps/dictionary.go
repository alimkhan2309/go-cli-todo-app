package maps

// ========================== Types
type Dictionary map[string]string

// ========================== Errors
type DictionaryErr string

func (e DictionaryErr) Error() string {
	return string(e)
}

var ErrNotFound = DictionaryErr("could not find the word you were looking for")
var ErrAlrExist = DictionaryErr("cannot add word because it already exists")
var ErrWordDoesNotExist = DictionaryErr("cannot perform operation on word because it does not exist")
var ErrCannotDelete = DictionaryErr("cannot delete because word not found")

// ========================== Methods
func (d Dictionary) Search(key string) (string, error) {
	definition, ok := d[key]

	if ok {
		return definition, nil
	}
	return "", ErrNotFound
}

func (d Dictionary) Append(key, word string) error {
	_, err := d.Search(key)

	switch err {
	case ErrNotFound:
		d[key] = word
	case nil:
		return ErrAlrExist
	default:
		return err
	}

	return nil
}

func (d Dictionary) Update(key, word string) error {
	// Check if key exists
	_, err := d.Search(key)

	switch err {
	case ErrNotFound:
		return ErrWordDoesNotExist
	case nil:
		d[key] = word
	default:
		return err
	}
	return nil
}

func (d Dictionary) Delete(key string) error {
	_, err := d.Search(key)

	switch err {
	case ErrNotFound:
		return ErrCannotDelete
	case nil:
		delete(d, key)
	default:
		return err
	}
	return nil
}
