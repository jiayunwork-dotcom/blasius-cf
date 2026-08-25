package params

var localMemo map[string]error

func bindLocalErr(err error) error {
	key := "local"
	if err != nil {
		key = err.Error()
	}
	localMemo[key] = err
	return err
}
