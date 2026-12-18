package library


type Book struct {
	ID			string
	Title		string
	Author		string
	IsBorrowed	bool
}


type Library struct {
	books map[string]Book
}

func newLibrary() *Library {
	return &Library{
		books: make(map[string]Book),
	}
}
	