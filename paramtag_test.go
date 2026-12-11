package paramtag

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
	"github.com/aws/aws-sdk-go-v2/service/ssm/types"
)

// The real v2 clients must keep satisfying the interfaces Load accepts.
var (
	_ SSMAPI            = (*ssm.Client)(nil)
	_ SecretsManagerAPI = (*secretsmanager.Client)(nil)
)

type MockSSMClient struct {
	Data map[string]types.Parameter
	// Decrypted records, per parameter name, the WithDecryption flag it was requested with.
	Decrypted map[string]bool
}

type MockSecretsManagerClient struct {
	Secrets map[string]string
}

func NewMockSecretsManagerClient() *MockSecretsManagerClient {
	return &MockSecretsManagerClient{
		Secrets: map[string]string{
			"mysecret": "supersecret",
		},
	}
}

func (m *MockSecretsManagerClient) GetSecretValue(ctx context.Context, input *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if val, ok := m.Secrets[aws.ToString(input.SecretId)]; ok {
		return &secretsmanager.GetSecretValueOutput{
			SecretString: aws.String(val),
		}, nil
	}
	return nil, fmt.Errorf("secret not found: %s", aws.ToString(input.SecretId))
}

func (c *MockSSMClient) GetParameters(ctx context.Context, i *ssm.GetParametersInput, _ ...func(*ssm.Options)) (*ssm.GetParametersOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var out = new(ssm.GetParametersOutput)
	if len(i.Names) > maxParameters {
		return nil, fmt.Errorf("max parameters exceeded: received %d, max %d", len(i.Names), maxParameters)
	}
	if c.Decrypted == nil {
		c.Decrypted = map[string]bool{}
	}
	for _, n := range i.Names {
		c.Decrypted[n] = aws.ToBool(i.WithDecryption)
		p, ok := c.Data[n]
		if !ok {
			out.InvalidParameters = append(out.InvalidParameters, n)
		} else {
			out.Parameters = append(out.Parameters, p)
		}
	}
	return out, nil
}

func param(name, value string) types.Parameter {
	return types.Parameter{
		Name:  aws.String(name),
		Type:  types.ParameterTypeString,
		Value: aws.String(value),
	}
}

func NewMockSSMClient() *MockSSMClient {
	return &MockSSMClient{
		Data: map[string]types.Parameter{
			"bool":            param("bool", "true"),
			"int":             param("int", "2"),
			"int8":            param("int8", "3"),
			"int16":           param("int16", "4"),
			"int32":           param("int32", "5"),
			"int64":           param("int64", "6"),
			"uint":            param("uint", "7"),
			"uint8":           param("uint8", "8"),
			"uint16":          param("uint16", "9"),
			"uint32":          param("uint32", "10"),
			"uint64":          param("uint64", "11"),
			"uintptr":         param("uintptr", "12"),
			"float32":         param("float32", "12.1"),
			"float64":         param("float64", "12.2"),
			"duration":        param("duration", "3600000000000"),
			"durationstring":  param("durationstring", "3600s"),
			"pbool":           param("pbool", "true"),
			"pint":            param("pint", "13"),
			"pint8":           param("pint8", "14"),
			"pint16":          param("pint16", "15"),
			"pint32":          param("pint32", "16"),
			"pint64":          param("pint64", "17"),
			"puint":           param("puint", "18"),
			"puint8":          param("puint8", "19"),
			"puint16":         param("puint16", "20"),
			"puint32":         param("puint32", "21"),
			"puint64":         param("puint64", "22"),
			"puintptr":        param("puintptr", "23"),
			"pfloat32":        param("pfloat32", "23.1"),
			"pfloat64":        param("pfloat64", "23.2"),
			"string":          param("string", "this is a string"),
			"pstring":         param("pstring", "this is a ptr to a string"),
			"sliceint":        param("sliceint", "1,2,3,4,5"),
			"pduration":       param("pduration", "3600000000000"),
			"pdurationString": param("pdurationstring", "3600s"),
			"simplejson":      param("simplejson", `{"F1": 1, "F2": "2"}`),
			"simplejsonarray": param("simplejsonarray", `[{"F1": 1, "F2": "2"}]`),
			"badjson":         param("badjson", "invalid"),
		},
	}
}

func NewTypes() *Types {
	return &Types{
		unexported: 100,
	}
}

type Types struct {
	Bool           bool          `ssm:"bool"`
	Int            int           `ssm:"int"`
	Int8           int8          `ssm:"int8"`
	Int16          int16         `ssm:"int16"`
	Int32          int32         `ssm:"int32"`
	Int64          int64         `ssm:"int64"`
	Uint           uint          `ssm:"uint"`
	Uint8          uint8         `ssm:"uint8"`
	Uint16         uint16        `ssm:"uint16"`
	Uint32         uint32        `ssm:"uint32"`
	Uint64         uint64        `ssm:"uint64"`
	Uintptr        uintptr       `ssm:"uintptr"`
	Float32        float32       `ssm:"float32"`
	Float64        float64       `ssm:"float64"`
	Duration       time.Duration `ssm:"duration"`
	DurationString time.Duration `ssm:"durationstring"`
	SecretValue    string        `secretmanager:"mysecret"`

	//UintptrStr uintptr

	PBool    *bool    `ssm:"pbool"`
	PInt     *int     `ssm:"pint"`
	PInt8    *int8    `ssm:"pint8"`
	PInt16   *int16   `ssm:"pint16"`
	PInt32   *int32   `ssm:"pint32"`
	PInt64   *int64   `ssm:"pint64"`
	PUint    *uint    `ssm:"puint"`
	PUint8   *uint8   `ssm:"puint8"`
	PUint16  *uint16  `ssm:"puint16"`
	PUint32  *uint32  `ssm:"puint32"`
	PUint64  *uint64  `ssm:"puint64"`
	PUintptr *uintptr `ssm:"puintptr"`
	PFloat32 *float32 `ssm:"pfloat32"`
	PFloat64 *float64 `ssm:"pfloat64"`

	String  string  `ssm:"string"`
	PString *string `ssm:"pstring"`

	Slice  []int  `ssm:"sliceint"`
	SliceP []*int `ssm:"sliceint"`

	Nested  Nested
	PNested *Nested

	Top  Top
	PTop *Top
	/*
		SliceN  []Nested
		SlicePN []*Nested
		PSliceN *[]Nested

		Interface  interface{}
		PInterface *interface{}
	*/
	unexported int
}

type str string

func (c *str) UnmarshalParameter(s string) error {
	*c = str("cs-" + s)
	return nil
}

type Nested struct {
	String  string  `ssm:"string"`
	PString *string `ssm:"pstring"`
}

type Top struct {
	String  string  `ssm:"string"`
	PString *string `ssm:"pstring"`
	Nested  Nested
}

func TestNonPtrAndNilInput(t *testing.T) {
	tests := map[string]struct {
		in   interface{}
		want error
	}{
		"nil":     {in: nil, want: &InvalidTypeError{Type: nil}},
		"non ptr": {in: struct{}{}, want: &InvalidTypeError{Type: reflect.TypeOf(struct{}{})}},
	}

	m := NewMockSSMClient()
	sm := NewMockSecretsManagerClient()
	for n, tc := range tests {
		err := Load(context.Background(), m, sm, tc.in)
		assert.EqualErrorf(t, err, tc.want.Error(), "unexpected error while executing test %s", n)
	}
}

func TestTypeConvert(t *testing.T) {
	ex := NewTypes()
	err := Load(context.Background(), NewMockSSMClient(), NewMockSecretsManagerClient(), ex)
	if err != nil {
		t.Fatal(err)
	}
}

func TestUnmarshalIface(t *testing.T) {
	tests := map[string]struct {
		in   interface{}
		want interface{}
	}{
		"unmarshal string type alias": {
			in: &struct {
				AliasString str `ssm:"string"`
			}{},
			want: &struct {
				AliasString str
			}{
				AliasString: "cs-this is a string",
			},
		}}

	for n, tc := range tests {
		err := Load(context.Background(), NewMockSSMClient(), NewMockSecretsManagerClient(), tc.in)
		if err != nil {
			t.Fatal(err)
		}
		assert.EqualValues(t, tc.in, tc.want, "test '%s' failed", n)
	}
}

func TestTypeConvertErrors(t *testing.T) {
	tests := map[string]struct {
		in   interface{}
		want error
	}{
		"invalid bool convert": {in: &struct {
			Bool bool `ssm:"string"`
		}{}, want: &ConvertTypeError{Field: "Bool", Type: "bool", Value: "this is a string"}},
		"invalid int convert": {in: &struct {
			Int int `ssm:"string"`
		}{}, want: &ConvertTypeError{Field: "Int", Type: "int", Value: "this is a string"}},
		"invalid uint convert": {in: &struct {
			UInt uint `ssm:"string"`
		}{}, want: &ConvertTypeError{Field: "UInt", Type: "uint", Value: "this is a string"}},
		"invalid float convert": {in: &struct {
			Float32 float32 `ssm:"string"`
		}{}, want: &ConvertTypeError{Field: "Float32", Type: "float32", Value: "this is a string"}},
		"invalid time.Duration convert": {in: &struct {
			Duration time.Duration `ssm:"string"`
		}{}, want: &ConvertTypeError{Field: "Duration", Type: "time.Duration", Value: "this is a string"}},
	}

	for n, tc := range tests {
		err := Load(context.Background(), NewMockSSMClient(), NewMockSecretsManagerClient(), tc.in)
		assert.EqualError(t, err, tc.want.Error(), "test '%s' failed", n)
	}
}

func TestInvalidParams(t *testing.T) {
	var c struct {
		Invalid string `ssm:"/no/such/param"`
	}
	err := Load(context.Background(), NewMockSSMClient(), NewMockSecretsManagerClient(), &c)
	assert.Error(t, err)
}

func TestMixedPlainAndDecryptParams(t *testing.T) {
	var c struct {
		Plain1   string `ssm:"string"`
		Plain2   bool   `ssm:"bool"`
		Decrypt1 int    `ssm:"int,decrypt"`
		Decrypt2 int32  `ssm:"int32,decrypt"`
		Secret   string `secretmanager:"mysecret"`
	}
	ssmClient := NewMockSSMClient()
	err := Load(context.Background(), ssmClient, NewMockSecretsManagerClient(), &c)
	assert.NoError(t, err)
	assert.Equal(t, c.Plain1, "this is a string")
	assert.Equal(t, c.Plain2, true)
	assert.Equal(t, c.Decrypt1, 2)
	assert.Equal(t, c.Decrypt2, int32(5))
	assert.Equal(t, c.Secret, "supersecret")
	// Without WithDecryption, SSM returns a SecureString's ciphertext rather than failing.
	assert.Equal(t, map[string]bool{"string": false, "bool": false, "int": true, "int32": true}, ssmClient.Decrypted)
}

type JSONTest struct {
	JSON  SimpleJSON  `ssm:"simplejson,json"`
	PJSON *SimpleJSON `ssm:"simplejson,json"`
	EJSON struct {
		F1 int
		F2 string
	} `ssm:"simplejson,json"`
	AJSON []SimpleJSON `ssm:"simplejsonarray,json"`
}

type SimpleJSON struct {
	F1 int
	F2 string
}

func TestJSON(t *testing.T) {
	var j JSONTest
	err := Load(context.Background(), NewMockSSMClient(), NewMockSecretsManagerClient(), &j)
	assert.NoError(t, err)
	s := SimpleJSON{F1: 1, F2: "2"}
	assert.Equal(t, s, j.JSON)
	assert.NotNil(t, j.PJSON)
	assert.Equal(t, s, *j.PJSON)
	assert.EqualValues(t, s, j.EJSON)
	assert.Len(t, j.AJSON, 1)
	assert.Equal(t, s, j.AJSON[0])
}

func TestJSONError(t *testing.T) {
	var j struct {
		SimpleJSON `ssm:"badjson,json"`
	}
	err := Load(context.Background(), NewMockSSMClient(), NewMockSecretsManagerClient(), &j)
	assert.Error(t, err)
}

func TestJSONWithUnmarshallerError(t *testing.T) {
	var j struct {
		Test str `ssm:"string,json"`
	}
	err := Load(context.Background(), NewMockSSMClient(), NewMockSecretsManagerClient(), &j)
	assert.Error(t, err)
}

func TestTagParse(t *testing.T) {
	tests := map[string]struct {
		in   interface{}
		data interface{}
		want *field
		err  error
	}{
		"key only": {in: struct {
			Field string `ssm:"parsed"`
		}{}, want: &field{key: "parsed"}, err: nil},
		"with decrypt": {in: struct {
			Field string `ssm:"parsed,decrypt"`
		}{}, want: &field{key: "parsed", decrypt: true}, err: nil},
		"without key": {in: struct {
			Field string `ssm:","`
		}{}, want: nil, err: &TagParseError{Tag: ",", Field: "Field"}},
		"empty tag": {in: struct {
			Field string `ssm:""`
		}{}, want: nil, err: nil},
		"ignoreKey": {in: struct {
			Field string `ssm:"-"`
		}{}, want: nil, err: nil},
		"with parameter": {in: struct {
			Fields string `ssm:"/{{.env}}/environment"`
		}{}, want: &field{key: "/dev/environment"},
			data: P{"env": "dev"}},
		"with json": {in: struct {
			Field string `ssm:"simplejson,json"`
		}{}, want: &field{key: "simplejson", json: true}, err: nil},
	}

	for n, tc := range tests {
		f := reflect.TypeOf(tc.in).Field(0) //Not the safest assumption
		tag, err := tag(f, tc.data)
		if tc.want != nil {
			assert.Equalf(t, tc.want.key, tag.key, "keys are do not match for test %s", n)
			assert.Equalf(t, tc.want.decrypt, tag.decrypt, "decrypt flag does not match for test %s", n)
		}
		if err != nil {
			assert.EqualError(t, err, tc.err.Error())
		}
	}
}

func TestSecretTagParse(t *testing.T) {
	tests := map[string]struct {
		in   interface{}
		data interface{}
		want *field
		err  error
	}{
		"key only": {in: struct {
			Field string `secretmanager:"parsed"`
		}{}, want: &field{key: "parsed"}, err: nil},
		"with decrypt (should be ignored)": {in: struct {
			Field string `secretmanager:"parsed,decrypt"`
		}{}, want: &field{key: "parsed", decrypt: false}, err: nil},
		"without key": {in: struct {
			Field string `secretmanager:","`
		}{}, want: nil, err: &TagParseError{Tag: ",", Field: "Field"}},
		"empty tag": {in: struct {
			Field string `secretmanager:""`
		}{}, want: nil, err: nil},
		"ignoreKey": {in: struct {
			Field string `secretmanager:"-"`
		}{}, want: nil, err: nil},
		"with parameter": {in: struct {
			Fields string `secretmanager:"/{{.env}}/environment"`
		}{}, want: &field{key: "/dev/environment"},
			data: P{"env": "dev"}},
		"with json": {in: struct {
			Field string `secretmanager:"simplejson,json"`
		}{}, want: &field{key: "simplejson", json: true}, err: nil},
	}

	for n, tc := range tests {
		f := reflect.TypeOf(tc.in).Field(0) //Not the safest assumption
		tag, err := tag(f, tc.data)
		if tc.want != nil {
			assert.Equalf(t, tc.want.key, tag.key, "keys are do not match for test %s", n)
			assert.Equalf(t, tc.want.decrypt, tag.decrypt, "decrypt flag does not match for test %s", n)
		}
		if err != nil {
			assert.EqualError(t, err, tc.err.Error())
		}
	}
}

func TestPartition(t *testing.T) {
	var tests = []struct {
		in   []bool
		lenp int
		lend int
	}{
		{nil, 0, 0},
		{[]bool{}, 0, 0},
		{[]bool{false}, 1, 0},
		{[]bool{true}, 0, 1},
		{[]bool{false, true}, 1, 1},
		{[]bool{true, false}, 1, 1},
		{[]bool{false, false}, 2, 0},
		{[]bool{true, true}, 0, 2},
		{[]bool{true, false, true}, 1, 2},
		{[]bool{false, true, false}, 2, 1},
		{[]bool{false, false, true}, 2, 1},
		{[]bool{true, false, false}, 2, 1},
		{[]bool{false, false, false}, 3, 0},
		{[]bool{true, true, true}, 0, 3},
	}
	for _, x := range tests {
		f := makePartitionFields(x.in)
		plain, decrypt := partitionFields(f, func(x *field) bool {
			return x.decrypt
		})
		assert.Len(t, plain, x.lenp)
		assert.Len(t, decrypt, x.lend)
		for i := range plain {
			assert.Equal(t, false, plain[i].decrypt)
		}
		for i := range decrypt {
			assert.Equal(t, true, decrypt[i].decrypt)
		}
	}
}

func makePartitionFields(x []bool) []*field {
	if x == nil {
		return nil
	}
	f := make([]*field, len(x))
	for i := range x {
		f[i] = &field{decrypt: x[i]}
	}
	return f
}

func TestNilClients(t *testing.T) {
	ctx := context.Background()

	var ssmOnly struct {
		String string `ssm:"string"`
	}
	assert.NoError(t, Load(ctx, NewMockSSMClient(), nil, &ssmOnly), "an unused nil Secrets Manager client is fine")
	assert.Equal(t, "this is a string", ssmOnly.String)

	var secretOnly struct {
		Secret string `secretmanager:"mysecret"`
	}
	assert.NoError(t, Load(ctx, nil, NewMockSecretsManagerClient(), &secretOnly), "an unused nil SSM client is fine")
	assert.Equal(t, "supersecret", secretOnly.Secret)

	var needsSecrets struct {
		String string `ssm:"string"`
		Secret string `secretmanager:"mysecret"`
	}
	assert.EqualError(t, Load(ctx, NewMockSSMClient(), nil, &needsSecrets),
		`no Secrets Manager client given, but field Secret is tagged secretmanager:"mysecret"`)

	var needsSSM struct {
		Decrypted string `ssm:"string,decrypt"`
	}
	assert.EqualError(t, Load(ctx, nil, NewMockSecretsManagerClient(), &needsSSM),
		`no SSM client given, but field Decrypted is tagged ssm:"string"`)
}

func TestContextIsPassedToClients(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var c struct {
		String string `ssm:"string"`
	}
	err := Load(ctx, NewMockSSMClient(), nil, &c)
	assert.Truef(t, errors.Is(err, context.Canceled), "want context.Canceled from SSM, got %v", err)

	var s struct {
		Secret string `secretmanager:"mysecret"`
	}
	err = Load(ctx, nil, NewMockSecretsManagerClient(), &s)
	assert.Truef(t, errors.Is(err, context.Canceled), "want context.Canceled from Secrets Manager, got %v", err)
}
