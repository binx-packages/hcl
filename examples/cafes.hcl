# The cafes that open this summer.
city = "Montreal"
tax  = 1 + gst + qst

prices = {
  latte = 5.25
  mocha = 5.25 + 0.50
}

cafe "plateau" {
  seats   = 24
  terrace = true

  address {
    street = "avenue du Mont-Royal"
    number = 415
  }
}

cafe "verdun" {
  address {
    street = "rue Wellington"
    number = max(3900, 3921)
  }
}
