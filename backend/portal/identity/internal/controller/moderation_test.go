package controller

import "testing"

func TestLocalRisk(t *testing.T) {
	for _, item := range []struct {
		text            string
		public, blocked bool
	}{
		{"一起散步，费用自理", true, false},
		{"请先转账再报名", false, true},
		{"联系我：138 0000 0000", true, true},
		{"联系我：138 0000 0000", false, false},
		{"手机摄影，微信报名", true, false},
	} {
		if localRisk(item.text, item.public) != item.blocked {
			t.Error(item.text)
		}
	}
}
