package main

// @title ESSP API
// @version 1.0
// @description External Service Simulation Platform - Multi-tenant simulation API for payment, shipping, tax, customs, and compliance services
// @termsOfService https://essp.local/terms

// @contact.name ESSP Support
// @contact.email support@essp.local

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /v1
// @schemes http https

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description API key authentication. Format: "Bearer essp_<key>"

// @securityDefinitions.apikey AdminAuth
// @in header
// @name Authorization
// @description Admin token authentication. Format: "Bearer <admin_token>"

// @tag.name Payment
// @tag.description Payment transaction operations

// @tag.name Tax
// @tag.description Tax calculation operations

// @tag.name Shipping
// @tag.description Shipping and logistics operations

// @tag.name Customs
// @tag.description Customs and import duty operations

// @tag.name Compliance
// @tag.description Food safety and compliance operations

// @tag.name Currency
// @tag.description Currency conversion and exchange-rate simulation

// @tag.name Notification
// @tag.description Email, SMS, push, and webhook notification simulation

// @tag.name Admin
// @tag.description Administrative operations (requires admin token)
//
// @tag.name Stripe
// @tag.description Stripe-compatible payment API
