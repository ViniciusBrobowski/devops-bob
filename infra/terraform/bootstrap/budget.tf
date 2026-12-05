# Controle de custo (ADR 0005). A conta é Pay As You Go: o que passa do Always
# Free é cobrado e a OCI não corta sozinha. O orçamento só ALERTA, não bloqueia.
resource "oci_budget_budget" "duna" {
  compartment_id = var.tenancy_ocid # orçamentos vivem na tenancy
  display_name   = "duna-cloud-mensal"
  description    = "Teto mensal do projeto Duna Cloud"

  amount       = var.budget_amount
  reset_period = "MONTHLY"

  target_type = "COMPARTMENT"
  targets     = [oci_identity_compartment.duna.id]
}

# Gasto real em 50% e 100% do teto; previsão de estouro em 100%.
resource "oci_budget_alert_rule" "actual_50" {
  budget_id      = oci_budget_budget.duna.id
  display_name   = "gasto-real-50"
  type           = "ACTUAL"
  threshold      = 50
  threshold_type = "PERCENTAGE"
  recipients     = var.alert_email
  message        = "Duna Cloud: 50% do orçamento mensal gasto."
}

resource "oci_budget_alert_rule" "actual_100" {
  budget_id      = oci_budget_budget.duna.id
  display_name   = "gasto-real-100"
  type           = "ACTUAL"
  threshold      = 100
  threshold_type = "PERCENTAGE"
  recipients     = var.alert_email
  message        = "Duna Cloud: orçamento mensal estourado. Desligue os recursos."
}

resource "oci_budget_alert_rule" "forecast_100" {
  budget_id      = oci_budget_budget.duna.id
  display_name   = "previsao-100"
  type           = "FORECAST"
  threshold      = 100
  threshold_type = "PERCENTAGE"
  recipients     = var.alert_email
  message        = "Duna Cloud: a previsão indica que o orçamento mensal vai estourar."
}
