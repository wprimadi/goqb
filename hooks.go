package goqb

// HookFunc is a callback function executed before or after an operation.
// It receives the table name and the data being operated on.
// Return an error to abort the operation (only applicable for Before hooks).
type HookFunc func(table string, data map[string]interface{}) error

// hookRegistry stores registered hooks for the DB instance.
type hookRegistry struct {
	beforeInsert []HookFunc
	afterInsert  []HookFunc
	beforeUpdate []HookFunc
	afterUpdate  []HookFunc
}

// BeforeInsert registers a hook that runs before each Insert operation.
func (d *DB) BeforeInsert(fn HookFunc) {
	d.hooks.beforeInsert = append(d.hooks.beforeInsert, fn)
}

// AfterInsert registers a hook that runs after each Insert operation.
func (d *DB) AfterInsert(fn HookFunc) {
	d.hooks.afterInsert = append(d.hooks.afterInsert, fn)
}

// BeforeUpdate registers a hook that runs before each Update operation.
func (d *DB) BeforeUpdate(fn HookFunc) {
	d.hooks.beforeUpdate = append(d.hooks.beforeUpdate, fn)
}

// AfterUpdate registers a hook that runs after each Update operation.
func (d *DB) AfterUpdate(fn HookFunc) {
	d.hooks.afterUpdate = append(d.hooks.afterUpdate, fn)
}

// runBeforeInsert executes all BeforeInsert hooks.
func (d *DB) runBeforeInsert(table string, data map[string]interface{}) error {
	for _, fn := range d.hooks.beforeInsert {
		if err := fn(table, data); err != nil {
			return err
		}
	}
	return nil
}

// runAfterInsert executes all AfterInsert hooks.
func (d *DB) runAfterInsert(table string, data map[string]interface{}) {
	for _, fn := range d.hooks.afterInsert {
		_ = fn(table, data)
	}
}

// runBeforeUpdate executes all BeforeUpdate hooks.
func (d *DB) runBeforeUpdate(table string, data map[string]interface{}) error {
	for _, fn := range d.hooks.beforeUpdate {
		if err := fn(table, data); err != nil {
			return err
		}
	}
	return nil
}

// runAfterUpdate executes all AfterUpdate hooks.
func (d *DB) runAfterUpdate(table string, data map[string]interface{}) {
	for _, fn := range d.hooks.afterUpdate {
		_ = fn(table, data)
	}
}
