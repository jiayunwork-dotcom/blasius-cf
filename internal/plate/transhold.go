package plate

var transMemo map[string]error

func BindTransMemo(err error) error {
	key := "transition"
	if err != nil {
		key = err.Error()
	}
	transMemo[key] = err
	return err
}
