package service

import (
	"mybookstore/global"
	"mybookstore/model"
)

func CreateBook(book *model.Book) error {
	return global.DB.Create(book).Error
}

func GetBook(id uint) (*model.Book, error) {
	var book model.Book
	err := global.DB.First(&book, id).Error
	return &book, err
}

func ListBooks() ([]model.Book, error) {
	var books []model.Book
	err := global.DB.Find(&books).Error
	return books, err
}

func UpdateBook(book *model.Book) error {
	return global.DB.Save(book).Error
}

func DeleteBook(id uint) error {
	return global.DB.Delete(&model.Book{}, id).Error
}
