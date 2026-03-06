# AlcheMyPDF API Logger

## Installation
```bash
go get github.com/onlineproducthouse/alchemypdf.api.logger
```

## Usage
Import:

```go
import (
  "github.com/onlineproducthouse/alchemypdf.api.logger/loggylog"
)
```

Call a method:
```go

// create a new instance
// httpstatuscode is used log any error with a matching http status code or greater.
loggylog := loggylog.New("None", 200)  // logs nothing
loggylog := loggylog.New("Panic", 200) // logs panic events
loggylog := loggylog.New("Fatal", 200) // logs fatal and all above events
loggylog := loggylog.New("Error", 500) // logs error and all above events
loggylog := loggylog.New("Debug", 200) // logs debugging and all above events
loggylog := loggylog.New("Warn", 200)  // logs warning and all above events
loggylog := loggylog.New("Info", 200)  // logs information and all above events

// log a message/error
loggylog.Panic("msg")
loggylog.Fatal("msg")
loggylog.Error(errors.New("msg"))
loggylog.Debug("msg")
loggylog.Warn("msg")
loggylog.Info("msg")
```

## Contributing
Pull requests are welcome. For major changes, please open an issue first
to discuss what you would like to change.

Please make sure to update tests as appropriate.

## License
[MIT](https://choosealicense.com/licenses/mit/)

