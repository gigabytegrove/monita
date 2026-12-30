package plugin

type dbStorageHandler struct {
	pluginID uint
	db       Database
}

func (c dbStorageHandler) Save(b []byte) error {
	// Only this column is written. A plugin can save at any moment, and must not
	// undo a settings change or bring back the enabled state from before.
	return c.db.UpdatePluginStorage(c.pluginID, b)
}

func (c dbStorageHandler) Load() ([]byte, error) {
	pluginConf, err := c.db.GetPluginConfByID(c.pluginID)
	if err != nil {
		return nil, err
	}
	return pluginConf.Storage, nil
}
