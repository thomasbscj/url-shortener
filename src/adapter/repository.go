package adapter

type Repository[T any] interface {
	Get(key string) (T, error)
	Create(T) (T, error)
}
