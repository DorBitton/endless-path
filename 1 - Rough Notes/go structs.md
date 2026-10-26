when we     have a related data we want to group together we should use a struct.


type person struct {
	name string
	age int
	pet string
}

a struct that was defined in a function will exists(can be used) only in the function. 

once a struct type is declared you can define variables of that type
var fred person

we use var since no value is assigned to fred, it gets the zeo value for the person struct type. also every field in the struct will be set to 0.

a struct literal can be assigned to a variable as well:

bob := person{}

Unlike maps, there is no difference between assigning an empty struct literal and not
assigning a value at all. Both initialize all fields in the struct to their zero values. There
are two styles for a nonempty struct literal. First, a struct literal can be specified as a
comma-separated list of values for the fields inside of braces:
julia := person{
"Julia",
40,
"cat",
}
When using this struct literal format, a value for every field in the struct must be
specified, and the values are assigned to the fields in the order they were declared in
the struct definition


The second struct literal style looks like the map literal style:
beth := person{
age: 30,
name: "Beth",
}

You use the names of the fields in the struct to specify the values. This style has some
advantages. It allows you to specify the fields in any order, and you don’t need to
provide a value for all fields. Any field not specified is set to its zero value.

A field in a struct is accessed with dot notation:
bob.name = "Bob"
fmt.Println(bob.name)

ust as you use brackets for both reading and writing to a map, you use dotted
notation for reading and writing to struct fields.


You can also declare that a variable implements a struct type without first giving the
struct type a name. This is called an anonymous struct:
var person struct {
name string
age int
pet string
}
person.name = "bob"
person.age = 50
person.pet = "dog"
pet := struct {
name string
kind string
}{
name: "Fido",
kind: "dog",
}

You might wonder when it’s useful to have a data type that’s associated only with a
single instance. Anonymous structs are handy in two common situations. The first is
when you translate external data into a struct or a struct into external data (like JSON
or Protocol Buffers). This is called unmarshaling and marshaling data, respectively.

Writing tests is another place where anonymous structs pop up.



Whether a struct is comparable depends on the struct’s fields. Structs that are entirely
composed of comparable types are comparable; those with slice or map fields are not

Unlike in Python or Ruby, in Go there’s no magic method that can be overridden
to redefine equality and make == and != work for incomparable structs. You can, of
course, write your own function that you use to compare structs.

Just as Go doesn’t allow comparisons between variables of different primitive types,
Go doesn’t allow comparisons between variables that represent structs of different
types. Go does allow you to perform a type conversion from one struct type to
another if the fields of both structs have the same names, order, and types. Let’s see what
this means. Given this struct:
type firstPerson struct {
name string
age int
}
you can use a type conversion to convert an instance of firstPerson to
secondPerson, but you can’t use == to compare an instance of firstPerson and
an instance of secondPerson, because they are different types:
type secondPerson struct {
name string
age int
}
You can’t convert an instance of firstPerson to thirdPerson, because the fields are
in a different order:
type thirdPerson struct {
age int
name string
}
64
|
Chapter 3: Composite TypesYou can’t convert an instance of firstPerson to fourthPerson because the field
names don’t match:
type fourthPerson struct {
firstName string
age
int
}
Finally, you can’t convert an instance of firstPerson to fifthPerson because there’s
an additional field:
type fifthPerson struct {
name
string
age
int
favoriteColor string
}
Anonymous structs add a small twist: if two struct variables are being compared and
at least one has a type that’s an anonymous struct, you can compare them without a
type conversion if the fields of both structs have the same names, order, and types.
You can also assign between named and anonymous struct types if the fields of both
structs have the same names, order, and types:
type firstPerson struct {
name string
age int
}
f := firstPerson{
name: "Bob",
age: 50,
}
var g struct {
name string
age int
}
// compiles -- can use = and == between identical named and anonymous structs
g = f
fmt.Println(f == g)



Note : I didn't understand the compare part in structs, when you can, why you would. 