package scanner_test

import (
	"log"
	reporter "shivamkedia17/golox/Lox/Reporter"
	scanner "shivamkedia17/golox/Lox/Scanner"
	"testing"
)

func init() {
	log.SetFlags(0)
}

func TestPrintHelloWorld(t *testing.T) {
	source := `
print "hello world :/";
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestStringExpression(t *testing.T) {
	source := `
	"some expression";
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestComparisons(t *testing.T) {
	source := `
1 == 2;         // false.
"cat" != "dog"; // true.
314 == "pi"; // false.
123 == "123"; // false.
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestLogicalOperators(t *testing.T) {
	source := `
!true;
!false;
true and false;
true or false;
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestVariableDeclaration(t *testing.T) {
	source := `
	var x = "hello world!"
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestBlock(t *testing.T) {
	source := `
{
	var y = "cat world domination";
}
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestIfElse(t *testing.T) {
	source := `
var animal = "chicken";
if (chicken == "goat") {
		print "yes";
} else {
		print "no";
}
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestWhileLoop(t *testing.T) {
	source := `
var a = 1;
while (a < 10) {
		print a;
		a = a + 1;
}
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestForLoop(t *testing.T) {
	source := `
for (var a = 1; a < 10; a = a + 1) {
		print a;
}
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestFunction(t *testing.T) {
	source := `
fun printSum(a, b) {
		print a + b;
}
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestComments(t *testing.T) {
	source := `
// these lines
// are full of just a bunch of
// random comments
// that make no sense
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestNestedFunctions(t *testing.T) {
	source := `
fun addPair(a, b) {
		return a + b;
}

fun identity(a) {
		return a;
}

print identity(addPair)(1, 2);
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestClass(t *testing.T) {
	source := `
class Breakfast {
		cook() {
				print "Eggs a-fryin'!";
		}

		serve(who) {
				print "Enjoy your breakfast, " + who + ".";
		}
}
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestClassInheritance(t *testing.T) {
	source := `
class Brunch < Breakfast {
		drink() {
				print "How about a Bloody Mary?";
		}
}
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}

func TestOperatorsAndComments(t *testing.T) {
	source := `
// this is a comment
(( )){} // grouping stuff
!*+-/=<> <= == // operators
`
	t.Logf("----------------------------------------")
	t.Log(source)
	r := reporter.NewErrorReporter()
	s := scanner.NewScanner(source, r)
	_ = s.ScanTokens()
}
