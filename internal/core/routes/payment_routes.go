// File: j-ticketing/internal/core/routes/payment_routes.go
package routes

import (
	"crypto/sha512"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"io"
	"j-ticketing/internal/core/handlers"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/config"
	"j-ticketing/pkg/models"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func SetupPaymentRoutes(app *fiber.App, paymentHandler *handlers.PaymentHandler, generalRepo *repositories.GeneralRepository, ticketGroupRepo *repositories.TicketGroupRepository, orderTicketGroupRepo *repositories.OrderTicketGroupRepository, cfg *config.Config) {
	paymentGroup := app.Group("/payment")

	paymentGroup.Get("/decrypt", func(c *fiber.Ctx) error {
		transactionData, err := paymentHandler.DecipherPayload(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(models.NewBaseErrorResponse(
				"Error decipher payload: "+err.Error(), nil,
			))
		}

		return c.JSON(fiber.Map{
			"success": transactionData.OrderNo != "",
			"data":    transactionData,
		})
	})

	// Payment return handler (callback from payment gateway - customer)
	paymentGroup.Get("/return", paymentHandler.PaymentReturn)

	// Payment return handler (callback from payment gateway - cronjob)
	paymentGroup.Get("/redirect", paymentHandler.PaymentRedirect)

	// Payment process - this will redirect to the payment gateway
	paymentGroup.Post("/process", func(c *fiber.Ctx) error {
		generalModel, _ := generalRepo.FindFirst()

		token := c.FormValue("token")
		orderNo := c.FormValue("orderNo")
		billId := c.FormValue("billId")
		productId := c.FormValue("productId")
		buyerName := c.FormValue("buyerName")
		buyerEmail := c.FormValue("buyerEmail")
		totalAmount := c.FormValue("totalAmount")
		productDesc := c.FormValue("productDesc")
		msgToken := c.FormValue("msgToken")
		bankCode := c.FormValue("bankCode")

		orderTicketGroup, _ := orderTicketGroupRepo.FindByOrderNo(orderNo)
		ticketGroup, _ := ticketGroupRepo.FindByID(orderTicketGroup.TicketGroupId)

		// Get the API key from config
		agToken := generalModel.JpAgToken

		// TODO - to be removed once the payment integration testing is done
		//        temp solution for handling multiple diff Merchant ID and API Key
		attractionType := ticketGroup.GroupNameEn
		if attractionType == "Eko Pelancongan Kampung Sungai Melayu" {
			agToken = generalModel.JpAgToken2
		}

		method := "getRedirectUrl"
		redirectUrl := cfg.Server.BackendBaseUrl + "/payment/return"

		log.Printf("Processing order no: %s", orderNo)

		// Calculate the jp_checksum as described
		// Concatenate the values in the required order: buyerName + agToken + orderNo + totalAmount
		concatenatedString := buyerName + agToken + orderNo + totalAmount
		log.Printf("Concatenated String for checksum: %s", concatenatedString)

		// Generate SHA-512 hash
		hasher := sha512.New()
		hasher.Write([]byte(concatenatedString))
		checksum := hex.EncodeToString(hasher.Sum(nil))
		log.Printf("Generated Checksum: %s", checksum)

		// Create form data for x-www-form-urlencoded request
		formData := url.Values{}
		formData.Set("jp_buyer_name", buyerName)
		if bankCode != "" {
			formData.Set("jp_bank_code", bankCode)
		}
		formData.Set("jp_token", token)
		formData.Set("jp_ag_token", agToken)
		formData.Set("bill_id", billId)
		formData.Set("jp_order_no", orderNo)
		if msgToken != "" {
			formData.Set("jp_msg_token", msgToken)
		}
		formData.Set("jp_total_amount", totalAmount)
		formData.Set("jp_product_id", productId)
		var truncatedDesc string
		if len(productDesc) > 25 {
			truncatedDesc = productDesc[0:25]
		} else {
			truncatedDesc = productDesc
		}
		formData.Set("jp_product_desc", truncatedDesc)
		formData.Set("jp_email", buyerEmail)
		formData.Set("method", method)
		formData.Set("jp_redirect_url", redirectUrl)
		formData.Set("jp_checksum", checksum)

		if bankCode != "" && msgToken != "" {
			formData.Set("jp_gateway", "2")
		} else {
			formData.Set("jp_gateway", "1963")
		}

		// Prepare the request URL - ensure it's using HTTPS
		apiURL := generalModel.JpGatewayUrl + generalModel.JpPaymentEndpoint

		// Log the request parameters for debugging
		log.Printf("Making request to: %s", apiURL)
		log.Printf("Payment request parameters: %v", formData)

		// Make the request directly in the browser - create an HTML form that auto-submits
		formHTML := `
			<!DOCTYPE html>
			<html>
			<head>
				<title>Redirecting to Payment Gateway</title>
				<style>
					body {
						font-family: Arial, sans-serif;
						text-align: center;
						margin-top: 50px;
					}
					.loader {
						border: 6px solid #f3f3f3;
						border-top: 6px solid #3498db;
						border-radius: 50%;
						width: 50px;
						height: 50px;
						animation: spin 2s linear infinite;
						margin: 20px auto;
					}
					@keyframes spin {
						0% { transform: rotate(0deg); }
						100% { transform: rotate(360deg); }
					}
				</style>
			</head>
			<body>
				<h2>Redirecting to Payment Gateway</h2>
				<div class="loader"></div>
				<p>Please wait, you will be redirected automatically...</p>
				
				<form id="paymentForm" action="` + apiURL + `" method="post">
			`

		// Add all the form fields
		for key, values := range formData {
			for _, value := range values {
				formHTML += `        <input type="hidden" name="` + key + `" value="` + value + `">
`
			}
		}

		formHTML += `
				</form>

				<script>
					// Auto-submit the form when the page loads
					document.addEventListener('DOMContentLoaded', function() {
						document.getElementById('paymentForm').submit();
					});
				</script>
			</body>
			</html>`

		// Return the form page
		c.Set("Content-Type", "text/html")
		return c.Status(200).SendString(formHTML)
	})

	// Payment success
	paymentGroup.Get("/success", func(c *fiber.Ctx) error {
		orderID := c.Query("order_id")
		transactionID := c.Query("transaction_id")

		return c.Render("success", fiber.Map{
			"Title":         "Payment Successful",
			"OrderID":       orderID,
			"TransactionID": transactionID,
		})
	})

	// Payment failure
	paymentGroup.Get("/failure", func(c *fiber.Ctx) error {
		errorCode := c.Query("error_code")
		errorMessage := c.Query("error_message")

		return c.Render("failure", fiber.Map{
			"Title":        "Payment Failed",
			"ErrorCode":    errorCode,
			"ErrorMessage": errorMessage,
		})
	})

	// API endpoint to generate a token
	paymentGroup.Post("/generateToken", func(c *fiber.Ctx) error {
		log.Printf("Full URL: %s", c.OriginalURL())
		log.Printf("attractionType: %s", c.Query("attractionType"))
		generalModel, _ := generalRepo.FindFirst()

		// Get the API key from config
		apiKey := generalModel.JpApiKey
		agToken := generalModel.JpAgToken

		// TODO - to be removed once the payment integration testing is done
		//        temp solution for handling multiple diff Merchant ID and API Key
		attractionType := c.Query("attractionType")
		if attractionType == "Eko Pelancongan Kampung Sungai Melayu" {
			agToken = generalModel.JpAgToken2
			apiKey = generalModel.JpApiKey2
		}

		// Create form data for x-www-form-urlencoded request
		formData := url.Values{}
		formData.Set("jp_ag_token", agToken)
		formData.Set("method", "getRedirectUrl")
		formData.Set("jp_gateway", "2")

		// Create a new HTTP client
		client := &http.Client{
			Timeout: time.Second * 30,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		}

		// Create a new request
		req, err := http.NewRequest("POST", generalModel.JpGatewayUrl+generalModel.JpRedflowEndpoint, strings.NewReader(formData.Encode()))
		if err != nil {
			log.Printf("Error creating request: %v", err)
			return c.JSON(fiber.Map{
				"success": false,
				"message": "Failed to create request",
			})
		}

		// Add headers
		req.Header.Add("jp-api-key", apiKey)
		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		// Execute the request
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Error executing request: %v", err)
			return c.JSON(fiber.Map{
				"success": false,
				"message": "Failed to connect to token service",
			})
		}
		defer resp.Body.Close()

		// Read the response body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Printf("Error reading response body: %v", err)
			return c.JSON(fiber.Map{
				"success": false,
				"message": "Failed to read response",
			})
		}

		// Parse the JSON response
		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			log.Printf("Error parsing JSON: %v", err)
			return c.JSON(fiber.Map{
				"success": false,
				"message": "Failed to parse response",
			})
		}

		// Check if the token generation was successful
		if success, ok := result["success"].(bool); ok && success {
			if responseMsg, ok := result["response_msg"].(map[string]interface{}); ok {
				if randKey, ok := responseMsg["rand_key"].(string); ok {
					// Return the token
					return c.JSON(fiber.Map{
						"success": true,
						"token":   randKey,
					})
				}
			}
		}

		// If we got here, something went wrong
		log.Printf("Failed to get token from response: %v", string(body))
		return c.JSON(fiber.Map{
			"success": false,
			"message": "Failed to extract token from response",
		})
	})

	// API endpoint to get bank list
	paymentGroup.Post("/bankList", func(c *fiber.Ctx) error {
		generalModel, _ := generalRepo.FindFirst()

		// Parse request body
		var request struct {
			Mode          string `json:"mode"`
			TicketGroupId uint   `json:"ticketGroupId"`
		}

		if err := c.BodyParser(&request); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": "Invalid request",
			})
		}

		// Determine the mode value
		var mode string
		if request.Mode == "individual" || request.Mode == "01" {
			mode = "01"
		} else {
			mode = "02"
		}

		ticketGroup, _ := ticketGroupRepo.FindByID(request.TicketGroupId)

		// Get the API key from config
		apiKey := generalModel.JpApiKey
		agToken := generalModel.JpAgToken

		// TODO - to be removed once the payment integration testing is done
		//        temp solution for handling multiple diff Merchant ID and API Key
		attractionType := ticketGroup.GroupNameEn
		if attractionType == "Eko Pelancongan Kampung Sungai Melayu" {
			agToken = generalModel.JpAgToken2
			apiKey = generalModel.JpApiKey2
		}

		// Create form data for x-www-form-urlencoded request
		formData := url.Values{}
		formData.Set("jp_ag_token", agToken)
		formData.Set("method", "getBankList")
		formData.Set("mode", mode)

		// Create a new HTTP client
		client := &http.Client{
			Timeout: time.Second * 30,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		}

		// Create a new request
		req, err := http.NewRequest("POST", generalModel.JpGatewayUrl+generalModel.JpBankListEndpoint, strings.NewReader(formData.Encode()))
		if err != nil {
			log.Printf("Error creating request: %v", err)
			return c.Status(500).JSON(fiber.Map{
				"success": false,
				"message": "Failed to create request",
			})
		}

		// Add headers
		req.Header.Add("jp-api-key", apiKey)
		req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

		// Execute the request
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Error executing request: %v", err)
			return c.Status(500).JSON(fiber.Map{
				"success": false,
				"message": "Failed to connect to bank list service",
			})
		}
		defer resp.Body.Close()

		// Read the response body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Printf("Error reading response body: %v", err)
			return c.Status(500).JSON(fiber.Map{
				"success": false,
				"message": "Failed to read response",
			})
		}

		// Parse the JSON response
		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			log.Printf("Error parsing JSON: %v", err)
			return c.Status(500).JSON(fiber.Map{
				"success": false,
				"message": "Failed to parse response",
			})
		}

		// Check if the request was successful
		if success, ok := result["success"].(bool); ok && success {
			// The response has a data field that contains a JSON string (not an object)
			// We need to parse this string into an array of bank objects
			if dataStr, ok := result["data"].(string); ok {
				var banks []map[string]interface{}
				if err := json.Unmarshal([]byte(dataStr), &banks); err != nil {
					log.Printf("Error parsing bank data: %v", err)
					return c.Status(500).JSON(fiber.Map{
						"success": false,
						"message": "Failed to parse bank data",
					})
				}

				// Return the parsed banks
				return c.JSON(fiber.Map{
					"success": true,
					"banks":   banks,
				})
			}
		}

		// If we got here, something went wrong
		log.Printf("Failed to get bank list from response: %v", string(body))
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve bank list",
		})
	})
}
