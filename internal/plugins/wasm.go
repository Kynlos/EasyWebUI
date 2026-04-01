package plugins

import (
	"context"
	"fmt"
	"os"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// WasmPlugin represents a loaded WebAssembly plugin
type WasmPlugin struct {
	Name    string
	runtime wazero.Runtime
	module  api.Module
}

// LoadWasmPlugin loads a WebAssembly module from a file
func LoadWasmPlugin(ctx context.Context, name, filePath string) (*WasmPlugin, error) {
	wasmBytes, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read wasm file: %w", err)
	}

	// Create a new WebAssembly Runtime.
	r := wazero.NewRuntime(ctx)

	// Instantiate WASI, which implements system I/O such as console output.
	wasi_snapshot_preview1.MustInstantiate(ctx, r)

	// Instantiate the guest Wasm into the same runtime.
	mod, err := r.Instantiate(ctx, wasmBytes)
	if err != nil {
		r.Close(ctx)
		return nil, fmt.Errorf("failed to instantiate wasm module: %w", err)
	}

	return &WasmPlugin{
		Name:    name,
		runtime: r,
		module:  mod,
	}, nil
}

// Close releases resources associated with the plugin
func (p *WasmPlugin) Close(ctx context.Context) error {
	return p.runtime.Close(ctx)
}

// ExecuteFunction calls an exported function in the Wasm module
// Note: This is a simplified example. Real Wasm plugins need complex memory management
// to pass strings/JSON back and forth.
func (p *WasmPlugin) ExecuteFunction(ctx context.Context, funcName string, args ...uint64) ([]uint64, error) {
	f := p.module.ExportedFunction(funcName)
	if f == nil {
		return nil, fmt.Errorf("function %s not exported by plugin", funcName)
	}

	res, err := f.Call(ctx, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute function: %w", err)
	}

	return res, nil
}
