# Where the servers are.
region = "ca-east" # Montreal

server "web" {
  size  = "small" # enough for now
  count = 2
}

# Nobody uses this one.
server "old" {
  size = "tiny"
}
