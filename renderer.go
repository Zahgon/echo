package echo

import "io"

type Renderer interface {
	Render(c *Context, w io.Writer, templateName string, data any) error
}

type TemplateRenderer struct {
	Template interface {
		ExecuteTemplate(wr io.Writer, name string, data any) error
	}
}

func (t *TemplateRenderer) Render(c *Context, w io.Writer, name string, data any) error {
	_ = "STUB: not implemented"
	return nil
}
