package docker

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Checkmarx/kics/v2/pkg/model"
	dockerParser "github.com/Checkmarx/kics/v2/pkg/parser/docker"
	"github.com/Checkmarx/kics/v2/pkg/utils"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

var OriginalData1 = `FROM alpine:3.7
RUN apk update \
	&& apk upgrade \
	&& apk add kubectl=1.20.0-r0 \
	&& rm -rf /var/cache/apk/*
ENTRYPOINT ["kubectl"]

FROM alpine:3.9
RUN apk update
RUN apk update && apk upgrade && apk add kubectl=1.20.0-r0 \
	&& rm -rf /var/cache/apk/*
ENTRYPOINT ["kubectl"]
`
var OriginalData2 = `FROM openjdk:10-jdk
VOLUME /tmp
ADD http://source.file/package.file.tar.gz /temp
RUN tar -xjf /temp/package.file.tar.gz \
	&& make -C /tmp/package.file \
	&& rm /tmp/ package.file.tar.gz
ARG JAR_FILE
ADD ${JAR_FILE} app.jar

FROM openjdk:11-jdk
VOLUME /tmp
ADD http://source.file/package.file.tar.gz /temp
RUN tar -xjf /temp/package.file.tar.gz \
	&& make -C /tmp/package.file \
	&& rm /tmp/ package.file.tar.gz
ARG JAR_FILE
ADD ${JAR_FILE} apps.jar
`

var OriginalData3 = `FROM alpine:3.7
RUN apk update \
	&& apk upgrade \
	&& apk add kubectl=1.20.0-r0 \
	&& rm -rf /var/cache/apk/*
ENTRYPOINT ["kubectl"]`

var OriginalData4 = `FROM openjdk:10-jdk
VOLUME /tmp
ADD http://source.file/package.file.tar.gz /temp
RUN tar -xjf /temp/package.file.tar.gz \
	&& make -C /tmp/package.file \
	&& rm /tmp/ package.file.tar.gz
ARG JAR_FILE
ADD ${JAR_FILE} apps.jar

FROM openjdk:10-jdk
VOLUME /tmp
ADD http://source.file/package.file.tar.gz /temp
RUN tar -xjf /temp/package.file.tar.gz \
	&& make -C /tmp/package.file \
	&& rm /tmp/ package.file.tar.gz
ARG JAR_FILE
ADD ${JAR_FILE} apps.jar
`

// TestDetectDockerLine tests the functions [DetectDockerLine()] and all the methods called by them
func TestDetectDockerLine(t *testing.T) { //nolint
	testCases := []struct {
		expected  model.VulnerabilityLines
		searchKey string
		file      *model.FileMetadata
	}{
		{
			expected: model.VulnerabilityLines{
				Line: 10,
				VulnLines: &[]model.CodeLine{
					{
						Position: 9,
						Line:     "RUN apk update",
					},
					{
						Position: 10,
						Line:     "RUN apk update && apk upgrade && apk add kubectl=1.20.0-r0 \\",
					},
					{
						Position: 11,
						Line:     "\t&& rm -rf /var/cache/apk/*",
					},
				},
			},
			searchKey: "FROM={{alpine:3.9}}.RUN={{apk update && apk upgrade && apk add kubectl=1.20.0-r0 	\u0026\u0026 rm -rf /var/cache/apk/*}}",
			file: &model.FileMetadata{
				ScanID:            "Test2",
				ID:                "Test2",
				Kind:              model.KindDOCKER,
				OriginalData:      OriginalData1,
				LinesOriginalData: utils.SplitLines(OriginalData1),
			},
		},
		{
			expected: model.VulnerabilityLines{
				Line: 17,
				VulnLines: &[]model.CodeLine{
					{
						Position: 16,
						Line:     "ARG JAR_FILE",
					},
					{
						Position: 17,
						Line:     "ADD ${JAR_FILE} apps.jar",
					},
					{
						Position: 18,
						Line:     "",
					},
				},
			},
			searchKey: "FROM={{openjdk:11-jdk}}.{{ADD ${JAR_FILE} apps.jar}}",
			file: &model.FileMetadata{
				ScanID:            "Test3",
				ID:                "Test3",
				Kind:              model.KindDOCKER,
				OriginalData:      OriginalData2,
				LinesOriginalData: utils.SplitLines(OriginalData2),
			},
		},
		{
			expected: model.VulnerabilityLines{
				Line: 6,
				VulnLines: &[]model.CodeLine{
					{
						Position: 4,
						Line:     `	&& apk add kubectl=1.20.0-r0 \`,
					},
					{
						Position: 5,
						Line:     "	&& rm -rf /var/cache/apk/*",
					},
					{
						Position: 6,
						Line:     `ENTRYPOINT ["kubectl"]`,
					},
				},
			},
			searchKey: "FROM={{alpine:3.7}}.ENTRYPOINT[kubectl]",
			file: &model.FileMetadata{
				ScanID:            "Test",
				ID:                "Test",
				Kind:              model.KindDOCKER,
				OriginalData:      OriginalData3,
				LinesOriginalData: utils.SplitLines(OriginalData3),
			},
		},
		{
			expected: model.VulnerabilityLines{
				Line: 17,
				VulnLines: &[]model.CodeLine{
					{
						Position: 16,
						Line:     "ARG JAR_FILE",
					},
					{
						Position: 17,
						Line:     "ADD ${JAR_FILE} apps.jar",
					},
					{
						Position: 18,
						Line:     "",
					},
				},
			},
			searchKey: "FROM={{openjdk:10-jdk(1)}}.{{ADD ${JAR_FILE} apps.jar}}^8",
			file: &model.FileMetadata{
				ScanID:            "Test4",
				ID:                "Test4",
				Kind:              model.KindDOCKER,
				OriginalData:      OriginalData4,
				LinesOriginalData: utils.SplitLines(OriginalData4),
			},
		},
	}

	for i, testCase := range testCases {
		detector := DetectKindLine{}
		t.Run(fmt.Sprintf("detectDockerLine-%d", i), func(t *testing.T) {
			v := detector.DetectLine(testCase.file, testCase.searchKey, 3, &zerolog.Logger{})
			require.Equal(t, testCase.expected, v)
		})
	}
}

// TestDetectDockerLineConcurrentAccess reproduces the data race triggered when multiple
// queries run in parallel (as the Inspector's worker pool does) and call DetectLine for the
// same file at the same time. DetectLine's prepareDockerFileLines/multiLineSpliter mutate the
// slice behind file.LinesOriginalData in place and that pointer is shared across every query
// that scans the same file, so concurrent calls race on it and can panic with
// "runtime error: slice bounds out of range [:-1]".
func TestDetectDockerLineConcurrentAccess(t *testing.T) {
	file := &model.FileMetadata{
		ScanID:            "TestConcurrent",
		ID:                "TestConcurrent",
		Kind:              model.KindDOCKER,
		OriginalData:      OriginalData1,
		LinesOriginalData: utils.SplitLines(OriginalData1),
	}

	searchKeys := []string{
		"FROM={{alpine:3.9}}.RUN={{apk update && apk upgrade && apk add kubectl=1.20.0-r0 	&& rm -rf /var/cache/apk/*}}",
		"FROM={{alpine:3.7}}.ENTRYPOINT[kubectl]",
		"FROM={{alpine:3.9}}.ENTRYPOINT[kubectl]",
	}

	var wg sync.WaitGroup
	for g := 0; g < 50; g++ {
		searchKey := searchKeys[g%len(searchKeys)]
		wg.Add(1)
		go func() {
			defer wg.Done()
			detector := DetectKindLine{}
			detector.DetectLine(file, searchKey, 3, &zerolog.Logger{})
		}()
	}
	wg.Wait()
}

// TestDetectDockerLineWithResolvedValues covers search keys built from values the parser resolved,
// which do not appear verbatim in the file
func TestDetectDockerLineWithResolvedValues(t *testing.T) {
	const variables = `FROM alpine:3.19
ENV APP_VERSION 1.6.0

RUN git clone https://example.com/app.git \
	&& git checkout rel/v$APP_VERSION

FROM alpine:3.18
ARG APP_DIR=app
RUN cd ${APP_DIR} && make
`

	tests := []struct {
		name      string
		content   string
		searchKey string
		wantLine  int
	}{
		{
			name:      "ENV value resolved in a multi-line RUN",
			content:   variables,
			searchKey: "FROM={{alpine:3.19}}.RUN={{git clone https://example.com/app.git \t&& git checkout rel/v1.6.0}}^0",
			wantLine:  4,
		},
		{
			name:      "ARG value resolved with braces",
			content:   variables,
			searchKey: "FROM={{alpine:3.18}}.RUN={{cd app && make}}^6",
			wantLine:  9,
		},
		{
			name:      "unresolved text still matches the original file first",
			content:   variables,
			searchKey: "FROM={{alpine:3.18}}.{{RUN cd ${APP_DIR} && make}}^6",
			wantLine:  9,
		},
		{
			name: "resolved value written literally in the instruction",
			content: `FROM alpine:3.19
ARG APP_DIR=app
RUN cd app && make
`,
			searchKey: "FROM={{alpine:3.19}}.RUN={{cd app && make}}^0",
			wantLine:  3,
		},
		{
			name: "resolved value also written literally in an earlier instruction",
			content: `FROM alpine:3.19
ARG APP_DIR=app
RUN echo "cd app && make" > notes.txt
RUN cd ${APP_DIR} && make
`,
			searchKey: "FROM={{alpine:3.19}}.RUN={{cd app && make}}^0",
			wantLine:  4,
		},
		{
			name: "resolved ENV value also written literally in an earlier instruction",
			content: `FROM alpine:3.19
ENV APP_DIR=app
RUN echo "cd app && make" > notes.txt
RUN cd $APP_DIR && make
`,
			searchKey: "FROM={{alpine:3.19}}.RUN={{cd app && make}}^0",
			wantLine:  4,
		},
		{
			name: "instruction written as is wins over an exec form that resolves to the same text",
			content: `FROM node:12
RUN ["sudo", "apt-get", "-q" ,"install", "apt-utils"]
RUN sudo apt-get -q install apt-utils
`,
			searchKey: "FROM={{node:12}}.RUN={{sudo apt-get -q install apt-utils}}^0",
			wantLine:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docs, _, err := (&dockerParser.Parser{}).Parse("Dockerfile", []byte(tt.content))
			require.NoError(t, err)

			file := &model.FileMetadata{
				Kind:              model.KindDOCKER,
				Document:          docs[0],
				OriginalData:      tt.content,
				LinesOriginalData: utils.SplitLines(tt.content),
			}
			got := DetectKindLine{}.DetectLine(file, tt.searchKey, 3, &zerolog.Logger{})
			require.Equal(t, tt.wantLine, got.Line)
		})
	}
}

func TestGetLineBySearchLine(t *testing.T) {
	content := `FROM alpine:3.19 AS build
RUN cd src
RUN cd src

FROM alpine:3.18
RUN apk add curl \
	&& cd lib
`
	docs, _, err := (&dockerParser.Parser{}).Parse("Dockerfile", []byte(content))
	require.NoError(t, err)

	tests := []struct {
		name       string
		searchLine []string
		wantLine   int
		wantFound  bool
	}{
		{name: "repeated instruction", searchLine: []string{"command", "alpine:3.19 AS build", "2"}, wantLine: 3, wantFound: true},
		{name: "multi-line instruction", searchLine: []string{"command", "alpine:3.18", "1"}, wantLine: 6, wantFound: true},
		{name: "unknown stage", searchLine: []string{"command", "alpine:3.17", "1"}},
		{name: "index out of range", searchLine: []string{"command", "alpine:3.18", "2"}},
		{name: "index not a number", searchLine: []string{"command", "alpine:3.18", "run"}},
		{name: "not an instruction path", searchLine: []string{"command", "alpine:3.18"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line, found := GetLineBySearchLine(docs[0], tt.searchLine)
			require.Equal(t, tt.wantFound, found)
			require.Equal(t, tt.wantLine, line)
		})
	}
}
