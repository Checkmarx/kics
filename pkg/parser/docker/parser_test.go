package docker

import (
	"reflect"
	"testing"

	"github.com/Checkmarx/kics/v2/pkg/model"
	"github.com/stretchr/testify/require"
)

// TestParser_GetKind tests the functions [GetKind()] and all the methods called by them
func TestParser_GetKind(t *testing.T) {
	p := &Parser{}
	require.Equal(t, model.KindDOCKER, p.GetKind())
}

// TestParser_SupportedExtensions tests the functions [SupportedExtensions()] and all the methods called by them
func TestParser_SupportedExtensions(t *testing.T) {
	p := &Parser{}
	require.Equal(t, []string{".dockerfile"}, p.SupportedExtensions())
}

// TestParser_SupportedExtensions tests the functions [SupportedTypes()] and all the methods called by them
func TestParser_SupportedTypes(t *testing.T) {
	p := &Parser{}
	require.Equal(t, map[string]bool{"dockerfile": true}, p.SupportedTypes())
}

// TestParser_Parse tests the functions [Parse()] and all the methods called by them
func TestParser_Parse(t *testing.T) {
	p := &Parser{}
	sample := []string{
		`
		FROM openjdk:11-jdk
		VOLUME /tmp
		ADD http://source.file/package.file.tar.gz /temp
		RUN tar --xjf /temp/package.file.tar.gz \
  			&& make -C /tmp/package.file \
  			&& rm /tmp/ package.file.tar.gz
		ARG JAR_FILE
		ADD ${JAR_FILE} app.jar
		ENTRYPOINT ["java","-Djava.security.egd=file:/dev/./urandom","-jar","/app.jar"]
		`,
		`
		FROM ubuntu:xenial
		RUN echo hi > /etc/hi.conf
		# kics-scan ignore-line
		CMD ["echo"]
		HEALTHCHECK --retries=5 CMD echo hi
		ONBUILD ADD foo bar
		ONBUILD RUN ["cat", "bar"]

		FROM ubuntu:xenial2
		RUN echo hi > /etc/hi.conf
		CMD ["echo"]
		`,
		`
		# kics-scan ignore-block
		FROM golang:alpine
		ENV CGO_ENABLED=0
		WORKDIR /app
		COPY . .
		RUN apk add --no-cache git \
     		&& git config \
      		--global \
      		url."https://${GIT_USER}:${GIT_TOKEN}@github.com".insteadOf \
      		"https://github.com"
		`,
		`
		ARG BASE_IMAGE=alpine
        ARG BASE_IMAGE_TAG=latest

        FROM ${BASE_IMAGE}:${BASE_IMAGE_TAG} as main
		`,
		`
		ARG BASE_IMAGE=alpine
        ARG BASE_IMAGE_TAG=latest=

        FROM ${BASE_IMAGE}:${BASE_IMAGE_TAG} as main
		`,
	}

	for idx, sampleFile := range sample {
		doc, igLines, err := p.Parse("Dockerfile", []byte(sampleFile))
		switch idx {
		case 0:
			require.NoError(t, err)
			require.Len(t, doc, 1)
			require.Len(t, doc[0]["command"], 1)
			require.Contains(t, doc[0]["command"], "openjdk:11-jdk")
			docJDk := doc[0]["command"].(map[string]interface{})["openjdk:11-jdk"]
			require.Len(t, docJDk, 7)
			require.Contains(t, docJDk.([]interface{})[5].(map[string]interface{})["Value"].([]interface{})[0], "${JAR_FILE}")
			// require.Equal(t, nil, igLines)
		case 1:
			require.NoError(t, err)
			require.Len(t, doc, 1)
			require.Len(t, doc[0]["command"], 2)
			require.Contains(t, doc[0]["command"], "ubuntu:xenial")
			require.Contains(t, doc[0]["command"], "ubuntu:xenial2")
			docXec := doc[0]["command"].(map[string]interface{})["ubuntu:xenial"]
			docXec2 := doc[0]["command"].(map[string]interface{})["ubuntu:xenial2"]
			require.Len(t, docXec, 6)
			require.Len(t, docXec2, 3)
			require.Contains(t, docXec.([]interface{})[3].(map[string]interface{})["Flags"].([]interface{})[0], "--retries=5")
			require.Contains(t, docXec.([]interface{})[4].(map[string]interface{})["SubCmd"], "add")
			require.Equal(t, []int{4, 5}, igLines)
		case 2:
			require.NoError(t, err)
			require.Len(t, doc, 1)
			require.Len(t, doc[0]["command"], 1)
			require.Contains(t, doc[0]["command"], "golang:alpine")
			docGoALP := doc[0]["command"].(map[string]interface{})["golang:alpine"]
			require.Len(t, docGoALP, 5)
			require.Contains(t, docGoALP.([]interface{})[4].(map[string]interface{})["Value"].([]interface{})[0], "${GIT_USER}")
			require.Equal(t, []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, igLines)
		case 3:
			require.NoError(t, err)
			require.Len(t, doc, 1)
			require.Len(t, doc[0]["command"], 1)
			require.Contains(t, doc[0]["command"], "${BASE_IMAGE}:${BASE_IMAGE_TAG} as main")
			c := doc[0]["command"].(map[string]interface{})["${BASE_IMAGE}:${BASE_IMAGE_TAG} as main"]
			require.Len(t, c, 1)
			require.Contains(t, c.([]interface{})[0].(map[string]interface{})["Value"].([]interface{})[0], "alpine:latest")
		case 4:
			require.NoError(t, err)
			require.Len(t, doc, 1)
			require.Len(t, doc[0]["command"], 1)
			require.Contains(t, doc[0]["command"], "${BASE_IMAGE}:${BASE_IMAGE_TAG} as main")
			c := doc[0]["command"].(map[string]interface{})["${BASE_IMAGE}:${BASE_IMAGE_TAG} as main"]
			require.Len(t, c, 1)
			require.Contains(t, c.([]interface{})[0].(map[string]interface{})["Value"].([]interface{})[0], "alpine:latest=")
		}
	}
}

// Test_Resolve tests the functions [Resolve()] and all the methods called by them
func Test_Resolve(t *testing.T) {
	parser := &Parser{}
	have := `
		FROM openjdk:11-jdk
		VOLUME /tmp
		ADD http://source.file/package.file.tar.gz /temp
		RUN tar --xjf /temp/package.file.tar.gz \
  			&& make -C /tmp/package.file \
  			&& rm /tmp/ package.file.tar.gz
		ARG JAR_FILE
		ADD ${JAR_FILE} app.jar
		ENTRYPOINT ["java","-Djava.security.egd=file:/dev/./urandom","-jar","/app.jar"]
		`

	resolved, err := parser.Resolve([]byte(have), "Dockerfile", true, 15)
	require.NoError(t, err)
	require.Equal(t, []byte(have), resolved)
}

// Test_GetCommentToken must get the token that represents a comment
func Test_GetCommentToken(t *testing.T) {
	parser := &Parser{}
	require.Equal(t, "#", parser.GetCommentToken())
}

func TestDocker_StringifyContent(t *testing.T) {
	type fields struct {
		parser Parser
	}
	type args struct {
		content []byte
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    string
		wantErr bool
	}{
		{
			name: "test stringify content",
			fields: fields{
				parser: Parser{},
			},
			args: args{
				content: []byte(`
FROM openjdk:11-jdk
VOLUME /tmp
ADD http://source.file/package.file.tar.gz /temp
RUN tar --xjf /temp/package.file.tar.gz \
	&& make -C /tmp/package.file \
	&& rm /tmp/ package.file.tar.gz
ARG JAR_FILE
ADD ${JAR_FILE} app.jar
ENTRYPOINT ["java","-Djava.security.egd=file:/dev/./urandom","-jar","/app.jar"]
`),
			},
			want: `
FROM openjdk:11-jdk
VOLUME /tmp
ADD http://source.file/package.file.tar.gz /temp
RUN tar --xjf /temp/package.file.tar.gz \
	&& make -C /tmp/package.file \
	&& rm /tmp/ package.file.tar.gz
ARG JAR_FILE
ADD ${JAR_FILE} app.jar
ENTRYPOINT ["java","-Djava.security.egd=file:/dev/./urandom","-jar","/app.jar"]
`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.fields.parser.StringifyContent(tt.args.content)
			require.Equal(t, tt.wantErr, (err != nil))
			require.Equal(t, tt.want, got)
		})
	}
}

// TestParser_Parse_DuplicateFROM tests that two FROM statements referencing the same image
// produce two distinct command groups in the parsed output
func TestParser_Parse_DuplicateFROM(t *testing.T) {
	p := &Parser{}
	sample := `FROM alpine:3.14
RUN echo "stage1"
FROM alpine:3.14
RUN echo "stage2"
`
	doc, _, err := p.Parse("Dockerfile", []byte(sample))
	require.NoError(t, err)
	require.Len(t, doc, 1)

	commands := doc[0]["command"].(map[string]interface{})

	require.Len(t, commands, 2)
	require.Contains(t, commands, "alpine:3.14")
	require.Contains(t, commands, "alpine:3.14(1)")
}

func TestParser_GetResolvedFiles(t *testing.T) {
	tests := []struct {
		name string
		want map[string]model.ResolvedFile
	}{
		{
			name: "test get resolved files",
			want: map[string]model.ResolvedFile{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Parser{}
			if got := p.GetResolvedFiles(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetResolvedFiles() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestParser_Parse_CaseInsensitive tests that the parser handles Dockerfile commands
// in a case-insensitive manner
func TestParser_Parse_CaseInsensitive(t *testing.T) {
	p := &Parser{}
	// baseline sample
	upper := `
FROM alpine:3.18
RUN echo "hello"
`
	lower := `
from alpine:3.18
run echo "hello"
`
	mixed := `
fRoM alpine:3.18
rUn echo "hello"
`

	docUpper, _, err := p.Parse("Dockerfile", []byte(upper))
	require.NoError(t, err)
	require.Len(t, docUpper, 1)
	cmdsUpper := docUpper[0]["command"].(map[string]interface{})["alpine:3.18"].([]interface{})

	docLower, _, err := p.Parse("Dockerfile", []byte(lower))
	require.NoError(t, err)
	require.Len(t, docLower, 1)
	cmdsLower := docLower[0]["command"].(map[string]interface{})["alpine:3.18"].([]interface{})
	require.Len(t, cmdsUpper, len(cmdsLower))

	docMixed, _, err := p.Parse("Dockerfile", []byte(mixed))
	require.NoError(t, err)
	require.Len(t, docMixed, 1)
	cmdsMixed := docMixed[0]["command"].(map[string]interface{})["alpine:3.18"].([]interface{})
	require.Len(t, cmdsUpper, len(cmdsMixed))

	for i := range cmdsUpper {
		require.Equal(t, cmdsUpper[i].(map[string]interface{})["Cmd"], cmdsMixed[i].(map[string]interface{})["Cmd"])
		require.Equal(t, cmdsUpper[i].(map[string]interface{})["Value"], cmdsMixed[i].(map[string]interface{})["Value"])
		require.Equal(t, cmdsUpper[i].(map[string]interface{})["Cmd"], cmdsLower[i].(map[string]interface{})["Cmd"])
		require.Equal(t, cmdsUpper[i].(map[string]interface{})["Value"], cmdsLower[i].(map[string]interface{})["Value"])
	}
}

// userValue parses the sample and returns the Value of the first USER command
func userValue(t *testing.T, sample string) []interface{} {
	t.Helper()
	p := &Parser{}
	doc, _, err := p.Parse("Dockerfile", []byte(sample))
	require.NoError(t, err)
	require.Len(t, doc, 1)
	for _, cmds := range doc[0]["command"].(map[string]interface{}) {
		for _, c := range cmds.([]interface{}) {
			cmd := c.(map[string]interface{})
			if cmd["Cmd"] == "user" {
				return cmd["Value"].([]interface{})
			}
		}
	}
	t.Fatal("no USER command found")
	return nil
}

// TestParser_Parse_ResolveVariablesWithCommonPrefix tests that variables whose names are a prefix of
// another variable are resolved deterministically. Go map iteration order is random, so the sample
// is parsed many times to make an order-dependent bug visible
func TestParser_Parse_ResolveVariablesWithCommonPrefix(t *testing.T) {
	tests := []struct {
		name   string
		sample string
		want   []interface{}
	}{
		{
			name:   "ARG without braces, prefix ARG declared first",
			sample: "FROM alpine:3.19\nARG APP=app\nARG APP_USER=root\nUSER $APP_USER\n",
			want:   []interface{}{"root"},
		},
		{
			name:   "ARG without braces, prefix ARG declared last",
			sample: "FROM alpine:3.19\nARG APP_USER=root\nARG APP=app\nUSER $APP_USER\n",
			want:   []interface{}{"root"},
		},
		{
			name:   "ARG with braces",
			sample: "FROM alpine:3.19\nARG APP=app\nARG APP_USER=root\nUSER ${APP_USER}\n",
			want:   []interface{}{"root"},
		},
		{
			name:   "ENV without braces",
			sample: "FROM alpine:3.19\nENV APP=app\nENV APP_USER=root\nUSER $APP_USER\n",
			want:   []interface{}{"root"},
		},
		{
			name:   "ENV with braces",
			sample: "FROM alpine:3.19\nENV APP=app\nENV APP_USER=root\nUSER ${APP_USER}\n",
			want:   []interface{}{"root"},
		},
		{
			name:   "multiple ENV in a single instruction",
			sample: "FROM alpine:3.19\nENV APP=app APP_USER=root\nUSER $APP_USER\n",
			want:   []interface{}{"root"},
		},
		{
			name:   "prefix variable still resolved when followed by a non name character",
			sample: "FROM alpine:3.19\nARG APP=app\nARG APP_USER=root\nUSER $APP:$APP_USER\n",
			want:   []interface{}{"app:root"},
		},
		{
			name:   "same variable used twice",
			sample: "FROM alpine:3.19\nARG U=root\nUSER $U:$U\n",
			want:   []interface{}{"root:root"},
		},
		{
			name:   "undefined variable is kept as is",
			sample: "FROM alpine:3.19\nARG APP=app\nUSER $APP_USER\n",
			want:   []interface{}{"$APP_USER"},
		},
		{
			name:   "substituted value is not expanded again",
			sample: "FROM alpine:3.19\nARG A=$B\nARG B=root\nUSER $A\n",
			want:   []interface{}{"$B"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 100; i++ {
				require.Equal(t, tt.want, userValue(t, tt.sample), "iteration %d", i)
			}
		})
	}
}

// Test_resolveArgsAndEnvs tests the variable substitution in isolation
func Test_resolveArgsAndEnvs(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		args   map[string]string
		want   []string
	}{
		{
			name:   "no variables",
			values: []string{"root"},
			args:   map[string]string{"A": "x"},
			want:   []string{"root"},
		},
		{
			name:   "empty args",
			values: []string{"$A"},
			args:   map[string]string{},
			want:   []string{"$A"},
		},
		{
			name:   "prefix collision",
			values: []string{"$APP_USER"},
			args:   map[string]string{"APP": "app", "APP_USER": "root"},
			want:   []string{"root"},
		},
		{
			name:   "braces next to word characters",
			values: []string{"${APP}_USER"},
			args:   map[string]string{"APP": "app", "APP_USER": "root"},
			want:   []string{"app_USER"},
		},
		{
			name:   "all occurrences and all values",
			values: []string{"$A-$A", "${A}"},
			args:   map[string]string{"A": "x"},
			want:   []string{"x-x", "x"},
		},
		{
			name:   "variable followed by a path",
			values: []string{"$DIR/bin"},
			args:   map[string]string{"DIR": "/opt", "DIR2": "/other"},
			want:   []string{"/opt/bin"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 100; i++ {
				got := resolveArgsAndEnvs(append([]string(nil), tt.values...), tt.args)
				require.Equal(t, tt.want, got, "iteration %d", i)
			}
		})
	}
}

// Test_saveEnvs tests that every key/value pair of an ENV instruction is saved.
// The BuildKit parser emits ENV values as [key, value, delimiter] triples
func Test_saveEnvs(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   map[string]string
	}{
		{name: "key=value", values: []string{"A", "1", "="}, want: map[string]string{"A": "1"}},
		{name: "key value", values: []string{"A", "1", ""}, want: map[string]string{"A": "1"}},
		{
			name:   "multiple pairs",
			values: []string{"A", "1", "=", "B", "2", "="},
			want:   map[string]string{"A": "1", "B": "2"},
		},
		{name: "empty", values: []string{}, want: map[string]string{}},
		{name: "incomplete triple is ignored", values: []string{"A", "1", "=", "B"}, want: map[string]string{"A": "1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, saveEnvs(map[string]string{}, tt.values))
		})
	}
}

// TestParser_Parse_ENVOverridesARG tests that an ENV declared after an ARG with the same name overrides it
func TestParser_Parse_ENVOverridesARG(t *testing.T) {
	sample := "FROM alpine:3.19\nARG U=root\nENV U=app\nUSER $U\n"
	for i := 0; i < 100; i++ {
		require.Equal(t, []interface{}{"app"}, userValue(t, sample), "iteration %d", i)
	}
}

// stageCommandValue parses the sample and returns the Value of the first cmd command of the given stage
func stageCommandValue(t *testing.T, sample, stage, cmd string) []interface{} {
	t.Helper()
	p := &Parser{}
	doc, _, err := p.Parse("Dockerfile", []byte(sample))
	require.NoError(t, err)
	require.Len(t, doc, 1)
	commands := doc[0]["command"].(map[string]interface{})
	require.Contains(t, commands, stage)
	for _, c := range commands[stage].([]interface{}) {
		command := c.(map[string]interface{})
		if command["Cmd"] == cmd {
			return command["Value"].([]interface{})
		}
	}
	t.Fatalf("no %s command found in stage %s", cmd, stage)
	return nil
}

// TestParser_Parse_VariableStageScope tests that ARG and ENV values follow the BuildKit stage scoping
func TestParser_Parse_VariableStageScope(t *testing.T) {
	tests := []struct {
		name   string
		sample string
		stage  string
		cmd    string
		want   []interface{}
	}{
		{
			name:   "ENV is not carried into an unrelated stage",
			sample: "FROM scratch AS builder\nENV ABC=/project\nFROM scratch\nWORKDIR /output$ABC\n",
			stage:  "scratch",
			cmd:    "workdir",
			want:   []interface{}{"/output$ABC"},
		},
		{
			name:   "ENV is not carried into an unrelated stage with the same base image",
			sample: "FROM alpine:3.19 AS builder\nENV U=root\nFROM alpine:3.19\nUSER $U\n",
			stage:  "alpine:3.19",
			cmd:    "user",
			want:   []interface{}{"$U"},
		},
		{
			name:   "ENV is still resolved in the stage that declares it",
			sample: "FROM scratch AS builder\nENV ABC=/project\nWORKDIR /output$ABC\nFROM scratch\n",
			stage:  "scratch AS builder",
			cmd:    "workdir",
			want:   []interface{}{"/output/project"},
		},
		{
			name:   "ENV is inherited by a stage built from the declaring stage",
			sample: "FROM alpine:3.19 AS builder\nENV U=root\nFROM builder\nUSER $U\n",
			stage:  "builder",
			cmd:    "user",
			want:   []interface{}{"root"},
		},
		{
			name:   "stage names are case insensitive",
			sample: "FROM alpine:3.19 AS Builder\nENV U=root\nFROM BUILDER\nUSER $U\n",
			stage:  "BUILDER",
			cmd:    "user",
			want:   []interface{}{"root"},
		},
		{
			name:   "ENV is inherited through a chain of stages",
			sample: "FROM alpine:3.19 AS a\nENV U=root\nFROM a AS b\nRUN true\nFROM b\nUSER $U\n",
			stage:  "b",
			cmd:    "user",
			want:   []interface{}{"root"},
		},
		{
			name:   "ENV from every level of a chain of stages is inherited",
			sample: "FROM scratch AS a\nENV A=/a\nFROM a AS b\nENV B=/b\nFROM b\nWORKDIR $A$B\n",
			stage:  "b",
			cmd:    "workdir",
			want:   []interface{}{"/a/b"},
		},
		{
			name:   "sibling stages do not share ENV",
			sample: "FROM scratch AS base\nFROM base AS a\nENV A=/a\nFROM base AS b\nENV B=/b\nFROM a\nWORKDIR /w$A$B\n",
			stage:  "a",
			cmd:    "workdir",
			want:   []interface{}{"/w/a$B"},
		},
		{
			name:   "ENV overridden in a derived stage does not change its parent",
			sample: "FROM alpine:3.19 AS a\nENV U=app\nFROM a AS b\nENV U=root\nFROM a\nUSER $U\n",
			stage:  "a",
			cmd:    "user",
			want:   []interface{}{"app"},
		},
		{
			name:   "ARG is not carried into an unrelated stage",
			sample: "FROM alpine:3.19 AS builder\nARG U=root\nFROM alpine:3.18\nUSER $U\n",
			stage:  "alpine:3.18",
			cmd:    "user",
			want:   []interface{}{"$U"},
		},
		{
			name:   "ARG is inherited by a stage built from the declaring stage",
			sample: "FROM alpine:3.19 AS builder\nARG U=root\nFROM builder\nUSER $U\n",
			stage:  "builder",
			cmd:    "user",
			want:   []interface{}{"root"},
		},
		{
			name:   "global ARG is not visible in a stage without being redeclared",
			sample: "ARG U=root\nFROM alpine:3.19\nUSER $U\n",
			stage:  "alpine:3.19",
			cmd:    "user",
			want:   []interface{}{"$U"},
		},
		{
			name:   "global ARG redeclared without a value takes the global default",
			sample: "ARG U=root\nFROM alpine:3.19\nARG U\nUSER $U\n",
			stage:  "alpine:3.19",
			cmd:    "user",
			want:   []interface{}{"root"},
		},
		{
			name:   "global ARG redeclared with a value takes the new value",
			sample: "ARG U=root\nFROM alpine:3.19\nARG U=app\nUSER $U\n",
			stage:  "alpine:3.19",
			cmd:    "user",
			want:   []interface{}{"app"},
		},
		{
			name:   "global ARG redeclared in one stage is not visible in the next one",
			sample: "ARG U=root\nFROM alpine:3.19\nARG U\nFROM alpine:3.18\nUSER $U\n",
			stage:  "alpine:3.18",
			cmd:    "user",
			want:   []interface{}{"$U"},
		},
		{
			name:   "global ARG keeps its default when a stage redeclares it with a new value",
			sample: "ARG U=root\nFROM alpine:3.19\nARG U=app\nFROM alpine:3.18\nARG U\nUSER $U\n",
			stage:  "alpine:3.18",
			cmd:    "user",
			want:   []interface{}{"root"},
		},
		{
			name:   "global ARG is resolved in FROM",
			sample: "ARG TAG=3.19\nFROM alpine:${TAG}\nUSER root\n",
			stage:  "alpine:${TAG}",
			cmd:    "from",
			want:   []interface{}{"alpine:3.19"},
		},
		{
			name:   "stage ARG is not resolved in a later FROM",
			sample: "FROM alpine:3.19 AS a\nARG TAG=3.18\nFROM alpine:${TAG}\n",
			stage:  "alpine:${TAG}",
			cmd:    "from",
			want:   []interface{}{"alpine:${TAG}"},
		},
		{
			name:   "stage ENV is not resolved in a later FROM",
			sample: "FROM alpine:3.19 AS a\nENV TAG=3.18\nFROM alpine:${TAG}\n",
			stage:  "alpine:${TAG}",
			cmd:    "from",
			want:   []interface{}{"alpine:${TAG}"},
		},
		{
			name:   "FROM a stage whose name is set by a global ARG inherits its ENV",
			sample: "ARG BASE=builder\nFROM alpine:3.19 AS builder\nENV U=root\nFROM ${BASE}\nUSER $U\n",
			stage:  "${BASE}",
			cmd:    "user",
			want:   []interface{}{"root"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 20; i++ {
				require.Equal(t, tt.want, stageCommandValue(t, tt.sample, tt.stage, tt.cmd), "iteration %d", i)
			}
		})
	}
}

// TestParser_Parse_BuildKitFixtures checks the resolved value of the last USER against BuildKit.
// Each want was taken from a real `docker build` of the sample on scratch, reading Config.User.
// BuildKit expands undefined variables to "", while KICS keeps them as written
func TestParser_Parse_BuildKitFixtures(t *testing.T) {
	tests := []struct {
		name   string
		sample string
		stage  string
		want   []interface{}
	}{
		// stage inheritance
		{
			name:   "child stage inherits the parent ARG",
			sample: "FROM scratch AS base\nARG APP_USER=root\nFROM base AS runtime\nUSER $APP_USER\n",
			stage:  "base AS runtime",
			want:   []interface{}{"root"},
		},
		{
			name:   "ARG is inherited through a chain of stages",
			sample: "FROM scratch AS a\nARG U=root\nFROM a AS b\nFROM b\nUSER $U\n",
			stage:  "b",
			want:   []interface{}{"root"},
		},
		{
			name:   "bare ARG in a child stage keeps the parent value",
			sample: "FROM scratch AS base\nARG U=root\nFROM base\nARG U\nUSER $U\n",
			stage:  "base",
			want:   []interface{}{"root"},
		},
		{
			name:   "bare ARG in a child stage takes the global default over the parent value",
			sample: "ARG U=glob\nFROM scratch AS base\nARG U=root\nFROM base\nARG U\nUSER $U\n",
			stage:  "base",
			want:   []interface{}{"glob"},
		},
		{
			name:   "child stage ARG does not flow back to the parent",
			sample: "FROM scratch AS a\nFROM a AS b\nARG U=root\nFROM a\nUSER $U\n",
			stage:  "a",
			want:   []interface{}{"$U"},
		},
		{
			name:   "parent ARG is not visible in an unrelated stage",
			sample: "FROM scratch AS a\nARG U=root\nFROM scratch\nUSER $U\n",
			stage:  "scratch",
			want:   []interface{}{"$U"},
		},
		{
			name:   "child stage ENV overrides an inherited ARG",
			sample: "FROM scratch AS a\nARG U=root\nFROM a\nENV U=app\nUSER $U\n",
			stage:  "a",
			want:   []interface{}{"app"},
		},
		{
			name:   "child stage ARG references a parent ENV",
			sample: "FROM scratch AS a\nENV D=/p\nFROM a\nARG X=$D/q\nUSER $X\n",
			stage:  "a",
			want:   []interface{}{"/p/q"},
		},
		{
			name:   "ENV is not carried into an unrelated stage",
			sample: "FROM scratch AS builder\nENV ABC=/project\nFROM scratch\nUSER /output$ABC\n",
			stage:  "scratch",
			want:   []interface{}{"/output$ABC"},
		},
		// chained values
		{
			name:   "ENV in the legacy key value form",
			sample: "FROM scratch\nENV U root\nUSER $U\n",
			stage:  "scratch",
			want:   []interface{}{"root"},
		},
		{
			name:   "ARG references an ARG",
			sample: "FROM scratch\nARG ABC=/project\nARG DEF=$ABC\nUSER $DEF/assets\n",
			stage:  "scratch",
			want:   []interface{}{"/project/assets"},
		},
		{
			name:   "ENV references an ENV",
			sample: "FROM scratch\nENV ABC=/project\nENV DEF=$ABC\nUSER $DEF/assets\n",
			stage:  "scratch",
			want:   []interface{}{"/project/assets"},
		},
		{
			name:   "ENV references itself",
			sample: "FROM scratch\nENV P=/a\nENV P=$P/b\nUSER $P\n",
			stage:  "scratch",
			want:   []interface{}{"/a/b"},
		},
		{
			name:   "ARG references itself",
			sample: "FROM scratch\nARG P=/a\nARG P=$P/b\nUSER $P\n",
			stage:  "scratch",
			want:   []interface{}{"/a/b"},
		},
		{
			name:   "ARG references an ENV",
			sample: "FROM scratch\nENV D=/p\nARG X=$D/q\nUSER $X\n",
			stage:  "scratch",
			want:   []interface{}{"/p/q"},
		},
		{
			name:   "ENV references an ARG",
			sample: "FROM scratch\nARG D=/p\nENV X=$D/q\nUSER $X\n",
			stage:  "scratch",
			want:   []interface{}{"/p/q"},
		},
		{
			name:   "global ARG references a global ARG",
			sample: "ARG A=/x\nARG B=$A/y\nFROM scratch\nARG B\nUSER $B\n",
			stage:  "scratch",
			want:   []interface{}{"/x/y"},
		},
		// several pairs in one instruction
		{
			name:   "ENV pairs of one instruction only see earlier instructions",
			sample: "FROM scratch\nENV A=1\nENV A=2 B=$A\nUSER $B\n",
			stage:  "scratch",
			want:   []interface{}{"1"},
		},
		{
			name:   "ARG pairs of one instruction are applied in order",
			sample: "FROM scratch\nARG A=1 B=$A\nUSER $B\n",
			stage:  "scratch",
			want:   []interface{}{"1"},
		},
		{
			name:   "every ARG of one instruction is saved",
			sample: "FROM scratch\nARG A=1 B=root\nUSER $B\n",
			stage:  "scratch",
			want:   []interface{}{"root"},
		},
		// precedence
		{
			name:   "ARG declared after an ENV overrides it",
			sample: "FROM scratch\nENV U=app\nARG U=root\nUSER $U\n",
			stage:  "scratch",
			want:   []interface{}{"root"},
		},
		{
			name:   "ENV declared after an ARG overrides it",
			sample: "FROM scratch\nARG U=root\nENV U=app\nUSER $U\n",
			stage:  "scratch",
			want:   []interface{}{"app"},
		},
		{
			name:   "variable with a common prefix",
			sample: "FROM scratch\nARG APP=app\nARG APP_USER=root\nUSER $APP_USER\n",
			stage:  "scratch",
			want:   []interface{}{"root"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 20; i++ {
				require.Equal(t, tt.want, stageCommandValue(t, tt.sample, tt.stage, "user"), "iteration %d", i)
			}
		})
	}
}
