package mjml_test

import (
	"errors"
	"fmt"

	mjml "github.com/remisb/mjml-mini"
)

func ExampleCompile() {
	src := []byte(`<mjml>
  <mj-head><mj-title>Welcome</mj-title></mj-head>
  <mj-body>
    <mj-section>
      <mj-column>
        <mj-text>Hello!</mj-text>
        <mj-button href="https://example.com">Start</mj-button>
      </mj-column>
    </mj-section>
  </mj-body>
</mjml>`)
	res, err := mjml.Compile(src, mjml.Options{Minify: true})
	if err != nil {
		panic(err)
	}
	fmt.Println(res.Title)
	fmt.Println(len(res.HTML) > 0)
	// Output:
	// Welcome
	// true
}

func ExampleError() {
	_, err := mjml.Compile([]byte(`<mjml>
  <mj-body>
    <mj-section><mj-column><mj-text colour="red">Hi</mj-text></mj-column></mj-section>
  </mj-body>
</mjml>`), mjml.Options{})
	var e *mjml.Error
	if errors.As(err, &e) {
		fmt.Println(e.Line, e.Col, e.Msg)
	}
	// Output:
	// 3 37 <mj-text> does not take the attribute colour
}
