package model_setting

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetMioRouterModelKindDefaultsCoverLiveCatalog(t *testing.T) {
	expected := map[string]MioRouterModelKind{
		"mtree/Papaya2.0":                 MioRouterModelKindChat,
		"mtree/Papaya2.0_Max":             MioRouterModelKindChat,
		"mtree/Quenepa3.8_flash":          MioRouterModelKindChat,
		"mtree/Quenepa_plus_character":    MioRouterModelKindChat,
		"mtree/Berry0.7_image":            MioRouterModelKindImage,
		"mtree/Berry0.7_image_pro":        MioRouterModelKindImage,
		"mtree/Faces_swap":                MioRouterModelKindImage,
		"mtree/Head_swap":                 MioRouterModelKindImage,
		"mtree/Quenepa-Image-2.1-pro":     MioRouterModelKindImage,
		"mtree/Quenepa-Image-2.1-turbo":   MioRouterModelKindImage,
		"mtree/Quenepa_image_2.0":         MioRouterModelKindImage,
		"mtree/Quenepa_image_2.0_pro":     MioRouterModelKindImage,
		"mtree/Quenepa_image_3.0":         MioRouterModelKindImage,
		"mtree/Quenepa_image_3.0_pro":     MioRouterModelKindImage,
		"mtree/Quenepa_image_edit2.1_pro": MioRouterModelKindImage,
		"mtree/Quenepa_image_edit_pro":    MioRouterModelKindImage,
		"mtree/Zimage1.0_pro":             MioRouterModelKindImage,
		"mtree/Zimage2.0_pro":             MioRouterModelKindImage,
		"mtree/Berry0.2_i2v_lora":         MioRouterModelKindVideo,
		"mtree/Berry0.2_i2v_pro":          MioRouterModelKindVideo,
		"mtree/Berry0.7_i2v":              MioRouterModelKindVideo,
		"mtree/Berry0.7_i2v_pro":          MioRouterModelKindVideo,
		"mtree/Berry0.7_videoedit":        MioRouterModelKindVideo,
		"mtree/Berry1.0":                  MioRouterModelKindVideo,
		"mtree/Berry1.0_FHD":              MioRouterModelKindVideo,
		"mtree/Berry1.0_FHD_Turbo":        MioRouterModelKindVideo,
		"mtree/Berry1.0_HD":               MioRouterModelKindVideo,
		"mtree/Berry1.0_HD_Turbo":         MioRouterModelKindVideo,
		"mtree/Berry1.0_SD":               MioRouterModelKindVideo,
		"mtree/Berry1.0_SD_Turbo":         MioRouterModelKindVideo,
		"mtree/Berry1.0_Turbo":            MioRouterModelKindVideo,
		"mtree/Flashvsr":                  MioRouterModelKindVideo,
		"mtree/Redberry1.0":               MioRouterModelKindVideo,
		"mtree/Redberry1.0_Turbo":         MioRouterModelKindVideo,
		"mtree/W_animate":                 MioRouterModelKindVideo,
		"mtree/Berry0.2_pro_prompt":       MioRouterModelKindUnclassified,
		"mtree/Zimage1.0_pro_prompt":      MioRouterModelKindUnclassified,
	}
	for modelName, kind := range expected {
		assert.Equal(t, kind, GetMioRouterModelKind(modelName), modelName)
	}
	assert.Equal(t, MioRouterModelKindUnclassified, GetMioRouterModelKind("mtree/Unknown1.0"))
}

func TestValidateMioRouterModelKeywords(t *testing.T) {
	assert.NoError(t, ValidateMioRouterModelKeywords(`["papaya", "deepseek"]`))
	assert.NoError(t, ValidateMioRouterModelKeywords(`[]`))
	assert.Error(t, ValidateMioRouterModelKeywords(`papaya`))
	assert.Error(t, ValidateMioRouterModelKeywords(`{"chat": "papaya"}`))
	assert.Error(t, ValidateMioRouterModelKeywords(`[1, 2]`))
}

func TestGetMioRouterModelKindUsesConfiguredKeywords(t *testing.T) {
	saved := mioRouterSettings
	t.Cleanup(func() { mioRouterSettings = saved })

	mioRouterSettings = MioRouterSettings{
		ChatModelKeywords:  []string{"  Mango "},
		ImageModelKeywords: []string{"mango_image"},
		VideoModelKeywords: []string{""},
	}

	assert.Equal(t, MioRouterModelKindChat, GetMioRouterModelKind("mtree/Mango1.0"))
	assert.Equal(t, MioRouterModelKindChat, GetMioRouterModelKind("mtree/Mango_image"), "chat is checked before image")
	assert.Equal(t, MioRouterModelKindUnclassified, GetMioRouterModelKind("mtree/Berry1.0"), "empty keywords never match")
}
