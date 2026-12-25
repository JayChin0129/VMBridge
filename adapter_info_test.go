package main

import (
	"reflect"
	"testing"
)

const springPom = `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0">
  <modelVersion>4.0.0</modelVersion>
  <parent>
    <groupId>org.springframework.boot</groupId>
    <artifactId>spring-boot-starter-parent</artifactId>
    <version>3.2.0</version>
  </parent>
  <groupId>com.example</groupId>
  <artifactId>demo</artifactId>
  <properties>
    <java.version>17</java.version>
  </properties>
  <modules>
    <module>core</module>
    <module>web/</module>
  </modules>
</project>`

const plainPom = `<project>
  <modelVersion>4.0.0</modelVersion>
  <groupId>com.example</groupId>
  <artifactId>plain</artifactId>
  <properties>
    <maven.compiler.release>11</maven.compiler.release>
  </properties>
  <build>
    <plugins>
      <plugin>
        <groupId>org.apache.maven.plugins</groupId>
        <artifactId>maven-jar-plugin</artifactId>
      </plugin>
    </plugins>
  </build>
</project>`

func TestAdapterInfoMavenSpring(t *testing.T) {
	files := []string{"pom.xml", "mvnw", "mvnw.cmd", "core/pom.xml"}
	got := adapterInfo(files, []byte(springPom))
	if got.Language != "maven" {
		t.Fatalf("language = %q, want maven", got.Language)
	}
	if got.JavaVersion != "17" {
		t.Errorf("java version = %q, want 17", got.JavaVersion)
	}
	if !got.Spring {
		t.Error("Spring = false, want true")
	}
	if !got.Wrapper || !got.WinWrapper {
		t.Errorf("wrapper = %v winWrapper = %v, want true/true", got.Wrapper, got.WinWrapper)
	}
	if want := []string{"core", "web"}; !reflect.DeepEqual(got.Modules, want) {
		t.Errorf("modules = %v, want %v", got.Modules, want)
	}
	if got.Requirements || got.PythonPackage {
		t.Errorf("python flags should be false: %+v", got)
	}
}

func TestAdapterInfoMavenPlainNoWrapper(t *testing.T) {
	got := adapterInfo([]string{"./pom.xml"}, []byte(plainPom))
	if got.Language != "maven" {
		t.Fatalf("language = %q, want maven", got.Language)
	}
	if got.JavaVersion != "11" {
		t.Errorf("java version = %q, want 11", got.JavaVersion)
	}
	if got.Spring {
		t.Error("Spring = true, want false")
	}
	if got.Wrapper || got.WinWrapper {
		t.Errorf("wrapper flags should be false: %v %v", got.Wrapper, got.WinWrapper)
	}
	if len(got.Modules) != 0 {
		t.Errorf("modules = %v, want none", got.Modules)
	}
}

func TestAdapterInfoMavenCompilerSourceFallback(t *testing.T) {
	pom := `<project><properties><maven.compiler.source>1.8</maven.compiler.source></properties></project>`
	got := adapterInfo([]string{"pom.xml"}, []byte(pom))
	if got.JavaVersion != "1.8" {
		t.Errorf("java version = %q, want 1.8", got.JavaVersion)
	}
}

func TestAdapterInfoMavenSpringPluginOnly(t *testing.T) {
	pom := `<project><build><plugins><plugin>
<groupId>org.springframework.boot</groupId>
<artifactId>spring-boot-maven-plugin</artifactId>
</plugin></plugins></build></project>`
	got := adapterInfo([]string{"pom.xml"}, []byte(pom))
	if !got.Spring {
		t.Error("Spring = false, want true via plugin")
	}
}

func TestAdapterInfoPythonEntriesOrder(t *testing.T) {
	files := []string{
		"README.md",
		"pyproject.toml",
		"requirements.txt",
		"app.py",
		"main.py",
		"tools/run.py",
		"zeta.py",
		"alpha.py",
		"beta.py",
	}
	got := adapterInfo(files, nil)
	if got.Language != "python" {
		t.Fatalf("language = %q, want python", got.Language)
	}
	want := []string{"main.py", "app.py", "alpha.py", "beta.py", "tools/run.py", "zeta.py"}
	if !reflect.DeepEqual(got.Entries, want) {
		t.Errorf("entries = %v, want %v", got.Entries, want)
	}
	if !got.Requirements {
		t.Error("Requirements = false, want true")
	}
	if !got.PythonPackage {
		t.Error("PythonPackage = false, want true")
	}
	if got.JavaVersion != "" || got.Spring || got.Wrapper || got.WinWrapper {
		t.Errorf("maven fields should be empty: %+v", got)
	}
}

func TestAdapterInfoPythonSetupPyOnly(t *testing.T) {
	got := adapterInfo([]string{"setup.py", "pkg/mod.py"}, nil)
	if got.Language != "python" {
		t.Fatalf("language = %q, want python", got.Language)
	}
	if !got.PythonPackage {
		t.Error("PythonPackage = false, want true")
	}
	if got.Requirements {
		t.Error("Requirements = true, want false")
	}
	if !reflect.DeepEqual(got.Entries, []string{"pkg/mod.py"}) {
		t.Errorf("entries = %v, want pkg/mod.py only", got.Entries)
	}
}

func TestAdapterInfoPythonRequirementsOnly(t *testing.T) {
	got := adapterInfo([]string{"requirements.txt", "requirements-dev.txt"}, nil)
	if got.Language != "python" {
		t.Fatalf("language = %q, want python", got.Language)
	}
	if !got.Requirements {
		t.Error("Requirements = false, want true")
	}
	if got.PythonPackage {
		t.Error("PythonPackage = true, want false")
	}
}

func TestAdapterInfoCustom(t *testing.T) {
	for _, files := range [][]string{
		nil,
		{"README.md", "Makefile"},
		{"docker-compose.yml", "scripts/build.sh"},
		{"src/main/java/App.java"},
	} {
		got := adapterInfo(files, nil)
		if got.Language != "custom" {
			t.Errorf("files %v => language %q, want custom", files, got.Language)
		}
		if got.Entries != nil || got.Modules != nil || got.JavaVersion != "" ||
			got.Spring || got.Wrapper || got.WinWrapper || got.Requirements || got.PythonPackage {
			t.Errorf("files %v => unexpected info %+v", files, got)
		}
	}
}

func TestAdapterInfoPomWinsOverPython(t *testing.T) {
	got := adapterInfo([]string{"pom.xml", "main.py", "requirements.txt"}, nil)
	if got.Language != "maven" {
		t.Fatalf("language = %q, want maven", got.Language)
	}
	if got.Requirements || len(got.Entries) != 0 {
		t.Errorf("python fields should be empty: %+v", got)
	}
}

func TestAdapterInfoSubdirPomIsNotRoot(t *testing.T) {
	got := adapterInfo([]string{"module/pom.xml", "module/mvnw"}, nil)
	if got.Language != "custom" {
		t.Fatalf("language = %q, want custom", got.Language)
	}
}

func TestAdapterInfoEmptyPomContent(t *testing.T) {
	got := adapterInfo([]string{"pom.xml"}, nil)
	if got.Language != "maven" {
		t.Fatalf("language = %q, want maven", got.Language)
	}
	if got.JavaVersion != "" || got.Spring || len(got.Modules) != 0 {
		t.Errorf("unexpected info %+v", got)
	}
}

func TestAdapterInfoDuplicatesAndSlashes(t *testing.T) {
	got := adapterInfo([]string{"main.py", "./main.py", "win\\app.py"}, nil)
	if got.Language != "python" {
		t.Fatalf("language = %q, want python", got.Language)
	}
	if want := []string{"main.py", "win/app.py"}; !reflect.DeepEqual(got.Entries, want) {
		t.Errorf("entries = %v, want %v", got.Entries, want)
	}
}

func TestJarCandidate(t *testing.T) {
	accept := []string{
		"target/app.jar",
		"target/app-1.0.0.jar",
		"target/app-1.0.0-SNAPSHOT.jar",
		"module/target/app.jar",
		"a/b/target/app-2.1-exec.jar",
		"./target/app.jar",
		"target/plain-app.jar",
	}
	for _, p := range accept {
		if !jarCandidate(p) {
			t.Errorf("jarCandidate(%q) = false, want true", p)
		}
	}

	reject := []string{
		"",
		"app.jar",
		"target/",
		"target/app.war",
		"target/app.txt",
		"target/original-app.jar",
		"target/original-app-1.0.jar",
		"target/app-sources.jar",
		"target/app-tests.jar",
		"target/app-javadoc.jar",
		"target/app-plain.jar",
		"target/app-1.0-sources.jar",
		"target/app-1.0-tests.jar",
		"target/app-1.0-javadoc.jar",
		"target/app-1.0-plain.jar",
		"target/classes/app.jar",
		"build/app.jar",
		"target/.jar",
	}
	for _, p := range reject {
		if jarCandidate(p) {
			t.Errorf("jarCandidate(%q) = true, want false", p)
		}
	}
}

func TestPomMetadata(t *testing.T) {
	const header = "<project><properties><maven.compiler.release>${first}</maven.compiler.release>"
	const footer = "</properties></project>"
	for _, test := range []struct {
		props, expected string
	}{
		{"<first>${java.version}</first><java.version>17</java.version>", "17"},
		{"<first>${other}</first>", "${first}"},
		{"<first>${other}</first><other>${third}</other><third>${other}</third>", "${first}"},
		{"<first>${first}</first>", "${first}"},
	} {
		if v := adapterInfo([]string{"pom.xml"}, []byte(header+test.props+footer)).JavaVersion; v != test.expected {
			t.Errorf("%s got %q want %q", test.props, v, test.expected)
		}
	}
	for _, name := range []string{"spring-boot-starter", "spring-boot-starter-web", "spring-boot-starterish"} {
		xml := "<project><dependencies><dependency><groupId>org.springframework.boot</groupId><artifactId>" + name + "</artifactId></dependency></dependencies></project>"
		if adapterInfo([]string{"pom.xml"}, []byte(xml)).Spring != (name != "spring-boot-starterish") {
			t.Error(name)
		}
	}
	for _, xml := range []string{header + "</properties>", header + footer + "<project/>", header + footer + "broken"} {
		got := adapterInfo([]string{"pom.xml"}, []byte(xml))
		if got.Language != "maven" || got.JavaVersion != "" || got.Spring || len(got.Modules) != 0 {
			t.Error("partial XML accepted", got)
		}
	}
}
