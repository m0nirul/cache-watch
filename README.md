# cache-watch

cache-watch is a Go library for monitoring and managing in-app cache usage. It provides developers with tools to track, purge, and optimize cached data in their web APIs.

## Features
- Real-time cache usage tracking
- Automated cache purging
- Customizable optimization rules

## Installation
```sh
# Clone repository
$ git clone https://github.com/yourusername/cache-watch.git

# Navigate to the project folder
$ cd cache-watch

# Fetch dependencies
$ go mod tidy
```

## Usage
Below is an example of how to use `cache-watch` in your project.

```go
package main

import (
	"fmt"
	"github.com/yourusername/cache-watch"
)

func main() {
	cache := cachewatch.New()
	cache.Set("key", "value")
	fmt.Println(cache.Get("key"))
}
```

## License
This project is licensed under the MIT license. See [LICENSE](LICENSE) for details.