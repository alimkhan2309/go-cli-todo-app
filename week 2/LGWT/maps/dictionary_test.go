package maps

import (
	"errors"
	"testing"
)

func TestSearch(t *testing.T) {
	dictionary := Dictionary{"test": "this is just a test"}

	t.Run("known word", func(t *testing.T) {
		got, _ := dictionary.Search("test")
		want := "this is just a test"

		assertStrings(t, got, want)
	})

	t.Run("unknown word", func(t *testing.T) {
		_, got := dictionary.Search("unknown")

		if got == nil {
			t.Fatal("expected to get an error.")
		}

		assertError(t, got, ErrNotFound) // Check if returns the right error
	})
}

func TestAdd(t *testing.T) {
	dictionary := Dictionary{}
	t.Run("Append", func(t *testing.T) {
		word := "test"
		definition := "this is just a test"

		dictionary.Append(word, definition)

		assertDefinition(t, dictionary, word, definition)
	})
	t.Run("Append existing", func(t *testing.T) {
		testDictionary := Dictionary{}
		word := "test"
		definition := "this is just a test"
		testDictionary.Append(word, definition)
		err := testDictionary.Append(word, definition)
		if err == nil {
			t.Fatal("Expected to fail but didn't")
		}
		assertError(t, err, ErrAlrExist)
		assertDefinition(t, testDictionary, word, definition)

		// assertDefinition(t, dictionary, word, definition)
	})
}

func TestUpdate(t *testing.T) {
	word, definition := "Lebron", "James"
	_, definition1 := "Charlie", "Kirk"
	dictionary := Dictionary{word: definition}

	t.Run("Update", func(tb *testing.T) {
		dictionary.Update(word, definition1)
		assertDefinition(tb, dictionary, word, definition1)
	})

	t.Run("Update returns not found", func(tb *testing.T) {
		dictionaryError := Dictionary{}
		err := dictionaryError.Update("DOESNOTEXIST", "test")
		if err == nil {
			tb.Fatal("Expected to fail but didn't")
		}
		assertError(tb, err, ErrWordDoesNotExist)
	})
}

func TestDelete(t *testing.T) {
	word, definition := "Lebron", "James"
	dictionary := Dictionary{word: definition}

	t.Run("Delete", func(tb *testing.T) {
		err := dictionary.Delete(word)
		assertError(t, err, nil)

		_, err = dictionary.Search(word)
		assertError(t, err, ErrNotFound)
	})
	t.Run("Delete Error", func(tb *testing.T) {
		err := dictionary.Delete("DOESNOTEXIST")
		if err == nil {
			tb.Fatal("Expected to fail but didn't")
		}
		assertError(tb, err, ErrCannotDelete)
	})
}

func assertStrings(t testing.TB, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func assertError(t testing.TB, got, want error) {
	t.Helper()

	if !errors.Is(got, want) {
		t.Errorf("Exapected to fail but didn't:\nGot: %q\nWant: %q", got, want)
	}
}
func assertDefinition(tb *testing.T, dictionary Dictionary, word, definition string) {
	tb.Helper()

	got, err := dictionary.Search(word)
	if err != nil {
		tb.Fatal("OOOPSIEEE!")
	}
	assertStrings(tb, got, definition)
}
