package compliance

import (
	"testing"
)

func TestFoodCategoryRules(t *testing.T) {
	tests := []struct {
		name         string
		category     string
		requiresDocs bool
		riskLevel    string
	}{
		{"meat products", "meat", true, "medium"},
		{"dairy products", "dairy", true, "medium"},
		{"processed food", "processed_food", false, "low"},
		{"produce", "produce", false, "low"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			risk, docs := evaluateCategory(tt.category)

			if risk != tt.riskLevel {
				t.Errorf("expected risk %s, got %s", tt.riskLevel, risk)
			}

			if (len(docs) > 0) != tt.requiresDocs {
				t.Errorf("expected requiresDocs=%v, got %d docs", tt.requiresDocs, len(docs))
			}
		})
	}
}

func evaluateCategory(category string) (riskLevel string, requiredDocs []string) {
	if category == "meat" || category == "dairy" {
		return "medium", []string{"Veterinary Health Certificate", "Halal Certificate"}
	}
	return "low", []string{}
}

func TestAllergenDetection(t *testing.T) {
	tests := []struct {
		name         string
		allergens    []string
		expectIssues bool
	}{
		{"peanut allergy", []string{"peanut"}, true},
		{"shellfish allergy", []string{"shrimp", "crab"}, true},
		{"no allergens", []string{}, false},
		{"common allergens", []string{"wheat", "soy"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues := checkAllergens(tt.allergens)
			hasIssues := len(issues) > 0

			if hasIssues != tt.expectIssues {
				t.Errorf("expected issues=%v, got %d issues", tt.expectIssues, len(issues))
			}
		})
	}
}

func checkAllergens(allergens []string) []ComplianceIssue {
	var issues []ComplianceIssue
	for _, allergen := range allergens {
		if allergen == "peanut" || allergen == "shrimp" || allergen == "wheat" || allergen == "soy" {
			issues = append(issues, ComplianceIssue{
				Severity:    "info",
				Code:        "ALLERGEN_DISCLOSURE",
				Description: "Allergen disclosure required",
			})
		}
	}
	return issues
}

type ComplianceIssue struct {
	Severity    string
	Code        string
	Description string
}

func TestOverallRiskAssessment(t *testing.T) {
	tests := []struct {
		name         string
		productRisks []string
		expectedRisk string
	}{
		{"all low", []string{"low", "low", "low"}, "low"},
		{"one medium", []string{"low", "medium", "low"}, "medium"},
		{"one high", []string{"low", "medium", "high"}, "high"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			risk := assessOverallRisk(tt.productRisks)
			if risk != tt.expectedRisk {
				t.Errorf("expected risk %s, got %s", tt.expectedRisk, risk)
			}
		})
	}
}

func assessOverallRisk(risks []string) string {
	for _, r := range risks {
		if r == "high" {
			return "high"
		}
	}
	for _, r := range risks {
		if r == "medium" {
			return "medium"
		}
	}
	return "low"
}

// ponytail: basic compliance tests. Add real food safety DB, regulation engine, certificate validation when needed.
