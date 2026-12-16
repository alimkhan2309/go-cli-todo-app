## Conccurency 
// go starts a new 'goroutine'
 go doSum()
connects `goroutines` so they send and receive values safely
prevents `data races` (when multiple things change something)

### Channels:
  - a way to safely manage concurrency
  
ch := make(chan Type)     

ch <- value
x  <- ch
#### buffered channel: stores a set number of values, before a send operation waits
make(chan Type, `capacity`)


### Iterating over channels:
for _, v := range ch {                                                      
    ...
}
 // the key here is that it will stop iterating once there is no more values in channel

### Anonymous functions
go func() {
		for i := 0; i < 10; i++ {
			fmt.Println(<-c)
		}
		quit <- 0
	}()

`close(ch)` // close channel, usually close in sender and not reciever

`select` let's a goroutine wait on more than one channel operation
a channel operation is a single send or receive expression on a channel inside a case branch