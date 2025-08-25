package models

import (
	"time"
)

type User struct {
	ID        uint      // Стандартное поле для первичного ключа
	Name      string    // Обычное строковое поле
	Email     string    // Указатель на строку, допускающий значения NULL
	Age       uint8     // Беззнаковое 8-битное целое число
	isActive  bool      // Использует sql.NullTime для полей времени, которые могут иметь значение NULL
	CreatedAt time.Time // Автоматически управляется GORM для времени создания
	UpdatedAt time.Time // Автоматически управляется GORM для времени обновления
}
