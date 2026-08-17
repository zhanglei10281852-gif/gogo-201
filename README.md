# retort

A stoichiometry engine served over HTTP. It reads a chemical formula and says what it is
made of, balances an equation exactly, and works out how much of everything a reaction
consumes and makes: which reagent runs out first, what comes off, what is left in the
flask, and what percentage of the theoretical yield was actually weighed.

Go standard library only. JSON over HTTP, no pages and no templates, no state on disk
and no outbound network of any kind: the element table, the worked examples and the
arithmetic are all inside the binary.

## Building and running

```
go build ./cmd/retort
./retort -addr :8080
```

Or in a container. The build stage runs `gofmt -l`, `go vet` and the tests, and the run
stage is `scratch` with nothing in it but the binary:

```
docker build -t retort .
docker run --rm -p 8080:8080 retort
```

## Routes

| route       | method | what it does                                                               |
| ----------- | ------ | -------------------------------------------------------------------------- |
| `/healthz`  | GET    | says the engine is up and how much it knows                                |
| `/elements` | GET    | the element table with its standard atomic weights                         |
| `/examples` | GET    | the worked examples that ship inside the binary                            |
| `/mass`     | POST   | molar mass and percentage composition of one or more formulas              |
| `/balance`  | POST   | the coefficients of an equation                                            |
| `/yield`    | POST   | how much of everything, forwards from reagents or backwards from a product |
| `/check`    | POST   | the lot, with the engine's own self-checks alongside                       |

A request that will not do is answered with 400 and a reason. The reason is the useful
part: an equation nobody can balance and an equation with a bracket left open are both
bad requests and the caller needs to know which.

## Formulas

Written the way a chemist writes them. Symbols with counts after them, groups in
brackets with counts after those, waters of crystallisation after a raised dot, and a
charge at the end after a caret.

```
$ curl -sX POST localhost:8080/mass -d '{"formulas":["Fe2(SO4)3","CuSO4·5H2O","SO4^2-"]}'
```

| written      | flat       | g/mol   | charge |
| ------------ | ---------- | ------- | ------ |
| `Fe2(SO4)3`  | `Fe2S3O12` | 399.858 | 0      |
| `CuSO4·5H2O` | `CuSO9H10` | 249.677 | 0      |
| `SO4^2-`     | `SO4^2-`   | 96.056  | −2     |

The five in front of the water multiplies the whole of it and not just its hydrogen,
which is why copper sulfate pentahydrate has nine oxygens in it and not four.

Symbols are case-significant and there is no way round it: `Co` is cobalt and `CO` is
carbon monoxide, `Cs` is caesium and `CS` is a carbon-sulfur fragment. A symbol is
looked up exactly as it was written, and a symbol that is not in the table gets told so,
with the right case suggested where that is the mistake.

The elements of a formula are kept in the order they were written, because that order is
how the formula reads: sulfuric acid is `H2SO4` and not `H2O4S`.

## Balancing

One equation per element, one unknown per substance, everything equal to nought. The
coefficients are the vectors the matrix of counts sends to nought, and the arithmetic on
the way to them is done in exact fractions rather than in floating point, because the
answers are whole numbers and a coefficient that comes out as 5.999999999999998 has to
be rounded, and the rounding is a guess.

```
$ curl -sX POST localhost:8080/balance -d '{"equation":"Fe + O2 -> Fe2O3"}'
{
  "balanced": "4 Fe + 3 O2 -> 2 Fe2O3",
  "coefficients": [4, 3, 2],
  "rank": 2,
  "freedom": 1,
  "massLeft": 319.379,
  "massRight": 319.379,
  "verified": true
}
```

The coefficients come back as the smallest whole numbers that balance the equation.
`8 Fe + 6 O2 -> 4 Fe2O3` is the same reaction and it is not the equation.

Charges balance too, so an equation of ions works:

```
$ curl -sX POST localhost:8080/balance -d '{"example":"permanganate"}'
"balanced": "MnO4^- + 5 Fe^2+ + 8 H^+ -> Mn^2+ + 5 Fe^3+ + 4 H2O"
```

The same substance may be written twice on a side. It happens when two equations are
added together, and `H2 + H2 + O2 -> H2O` means what it says: four moles of hydrogen,
the same as `2 H2`. Repeated substances are gathered into one, because two columns of
the same thing would leave the balance with a free choice between them and no reason to
prefer either.

### An equation that does not determine its own coefficients

```
$ curl -sX POST localhost:8080/balance -d '{"example":"burning-carbon"}'
{"error":"\"C + O2 -> CO + CO2\" does not determine its own coefficients: 4 substance(s)
over a matrix of rank 2 leave 2 independent balancing(s), of which
2 C + O2 -> 2 CO and C + O2 -> CO2 are two; say which of them is wanted by writing the
ratio into the equation"}
```

Carbon burning to a mixture of the two oxides is the standard case. Every ratio of the
two products balances, and picking one is a decision about the chemistry that the
arithmetic has no way to make. Handing back one of infinitely many answers as though it
were the answer is worse than refusing, because there is nothing in it to say the others
exist.

## Yields

A balanced equation is a ratio, and a ratio answers nothing on its own. Together with an
amount it answers everything else.

```
$ curl -sX POST localhost:8080/yield \
    -d '{"example":"thermite","amounts":[{"formula":"Al","grams":27},{"formula":"Fe2O3","grams":500}]}'
"balanced": "2 Al + Fe2O3 -> Al2O3 + 2 Fe",
"limiting": "Al",
"extent": 0.5003,
"yield": 106.897
```

Twenty-seven grams of aluminium against five hundred of iron oxide: the aluminium runs
out first, so it is the limiting reagent and putting more oxide in changes nothing. The
oxide left in the crucible comes back under `leftover`.

The question is also asked backwards. Given a wanted amount of a product, how much of
each reagent has to go in:

```
$ curl -sX POST localhost:8080/yield -d '{"example":"limewater","target":{"formula":"CO2","grams":10}}'
"balanced": "CaCO3 + 2 HCl -> CaCl2 + H2O + CO2",
"extent": 0.2272,
"backwards": true,
"target": "CO2"
```

There is no limiting reagent in that direction, because nothing has been put in yet: the
extent comes from the target and the reagents follow from it. The answer says so rather
than naming one.

And where a product was actually weighed, the percentage yield comes with it:

```
$ curl -sX POST localhost:8080/yield \
    -d '{"example":"blue-vitriol","amounts":[{"formula":"CuSO4·5H2O","grams":249.68}],
         "weighed":{"formula":"CuSO4","grams":150}}'
"weighed": "CuSO4", "actual": 150, "percent": 93.98
```

## check

`/check` runs an equation through the lot and answers with the engine's own self-checks
alongside the working, which is what a caller uses to satisfy themselves it is sound.

```
$ curl -sX POST localhost:8080/check -d '{"example":"rust"}'
"checks": {
  "balances": true,   the coefficients really do balance it, element by element and for charge
  "lowest":   true,   they are the smallest whole numbers that do
  "intact":   true,   every substance is still the substance that was written
  "closes":   true,   a turn of the equation weighs the same on both sides
  "agrees":   true    where coefficients were written in, they are the ones it worked out
},
"sound": true
```

The third of those has nothing to do with chemistry. Nothing in a balancing changes a
formula, so a formula that no longer reads as it was written has been worked on by
something that was handed it, and every mass taken from it afterwards is wrong without
saying so.
