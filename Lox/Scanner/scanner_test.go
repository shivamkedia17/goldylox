package scanner_test

var testcases = [...]string{
	`
print "hello world :/";
`,
	`
	"some expression";
`,
	`
1 == 2;         // false.
"cat" != "dog"; // true.
314 == "pi"; // false.
123 == "123"; // false.
`,
	`
!true;
!false;
true and false;
true or false;
`,
	`
	var x = "hello world!"
`,
	`
{
	var y = "cat world domination";
}
`,
	`
var animal = "chicken";
if (chicken == "goat") {
		print "yes";
} else {
		print "no";
}
`,
	`
var a = 1;
while (a < 10) {
		print a;
		a = a + 1;
}
`,
	`
for (var a = 1; a < 10; a = a + 1) {
		print a;
}
`,
	`
fun printSum(a, b) {
		print a + b;
}
`,
	`
// these lines
// are full of just a bunch of
// random comments
// that make no sense
`,
	`
fun addPair(a, b) {
		return a + b;
}

fun identity(a) {
		return a;
}

print identity(addPair)(1, 2);
`,
	`
class Breakfast {
		cook() {
				print "Eggs a-fryin'!";
		}

		serve(who) {
				print "Enjoy your breakfast, " + who + ".";
		}
}
`,
	`
class Brunch < Breakfast {
		drink() {
				print "How about a Bloody Mary?";
		}
}
`,
	`
// this is a comment
(( )){} // grouping stuff
!*+-/=<> <= == // operators
`,
}
