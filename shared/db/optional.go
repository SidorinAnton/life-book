package db

// - Set=false            --> поле не пришло, не трогаем
// - Set=true, Value=nil  --> пришло null, обнуляем
// - Set=true, Value!=nil --> пришло значение, обновляем
type Optional[T any] struct {
	Set   bool
	Value *T
}

// Some -- поле пришло со значением.
func Some[T any](v T) Optional[T] {
	return Optional[T]{Set: true, Value: &v}
}

// Null -- поле пришло явным null (обнуление).
func Null[T any]() Optional[T] {
	return Optional[T]{Set: true, Value: nil}
}

// None -- поле не пришло.
func None[T any]() Optional[T] {
	return Optional[T]{}
}

// OptFromPtr — удобный хелпер для handler: если в proto пришло *T,
// возвращает Some(*p), иначе None.
func OptFromPtr[T any](p *T) Optional[T] {
	if p == nil {
		return None[T]()
	}
	return Some(*p)
}

// OptFromPtrCast превращает *string из proto в db.Optional[MyEnum].
// Удобно для enum-полей, которые в proto представлены как *string
func OptFromPtrCast[T ~string](p *string) Optional[T] {
	if p == nil {
		return None[T]()
	}
	v := T(*p)
	return Some(v)
}
