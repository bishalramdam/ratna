package engine

// loaderForTest gives tests the engine's module loader.
func (e *evalEngine) loaderForTest() *loader {
	return e.env.Module().Importer.(*loader)
}

func (e *vmEngine) loaderForTest() *loader {
	return e.machine.Main().Importer.(*loader)
}
