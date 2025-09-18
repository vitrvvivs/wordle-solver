Data set from https://gist.github.com/scholtes/94f3c0303ba6a7768b47583aff36654d

```
Usage: ./main [options] [prior-guesses] [prior-outcomes]

When run without prior-guesses, gives the best opening words

Options:
  -help
    	Show usage information

Arguments:
  prior-guesses    Comma-separated list of prior guess words (e.g., 'apple,stone')
  prior-outcomes   Comma-separated list of outcome strings, one per guess (e.g., 'GY_GY,g...y')
                   where G=match, Y=partial, anything_else=elimination

Examples:
  ./main
  ./main 'apple,stone' 'GY_GY,g...y'
```
