variable "cities" {
  default = ["Montreal", "Laval", "Quebec"]
}

function "slug" {
  params = [name]
  result = replace(lower(name), " ", "-")
}

job "report" {
  title = "Sales of ${join(", ", var.cities)}"

  dynamic "step" {
    for_each = [for c in var.cities : c if c != "Laval"]

    content {
      run  = "report --city=${slug(step.value)}"
      text = "%{ if step.key == 0 }The first one%{ else }After ${step.key} other%{ endif }"
    }
  }
}
