package main

import "fmt"

// PROTOTYPE
// Create a new object by COPYING (cloning) an existing one,
// instead of building it again from scratch.
// Useful when creating the object is SLOW or EXPENSIVE.
//
// Payment example: before every payment we need the merchant's settings
// (currency, fee %, metadata). Loading them from the DB is slow, so we load
// them ONCE as a template and clone it for each new payment.
//
// Interview tip: `copy := *p` is a SHALLOW copy. Maps and slices inside the
// struct are still SHARED between the copies. Changing one changes all.
// So Clone() must make a new map (DEEP copy).

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type Payment struct {
	MerchantID string
	Currency   string
	FeePercent int64
	Amount     int64
	Metadata   map[string]string
}

// pretend this is a slow DB call
func LoadMerchantTemplate(merchantID string) *Payment {
	fmt.Println("loading merchant settings from DB (slow, done once)")
	return &Payment{
		MerchantID: merchantID,
		Currency:   "INR",
		FeePercent: 2,
		Metadata:   map[string]string{"merchant": merchantID},
	}
}

func (p *Payment) Clone() *Payment {
	copy := *p // shallow copy: Metadata map is still shared here

	// deep copy the map so each payment has its own
	copy.Metadata = make(map[string]string)
	for k, v := range p.Metadata {
		copy.Metadata[k] = v
	}
	return &copy
}

func main() {
	template := LoadMerchantTemplate("merchant_1")

	p1 := template.Clone()
	p1.Amount = 500_00
	p1.Metadata["order"] = "order_1"

	p2 := template.Clone()
	p2.Amount = 900_00
	p2.Metadata["order"] = "order_2"

	fmt.Println("p1:", rupees(p1.Amount), p1.Metadata)
	fmt.Println("p2:", rupees(p2.Amount), p2.Metadata)
	fmt.Println("template unchanged:", template.Metadata)
}
