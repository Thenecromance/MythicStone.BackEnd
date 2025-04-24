package imageservice

import (
	"MythicStone/v1/Converters/ClassesConverter"
	"MythicStone/v1/Converters/SpecializationConverter"
	"MythicStone/v1/services/playerService"
	"fmt"
	"image"
	"image/draw"

	"github.com/fogleman/gg"
)

func mergeImages(img1, img2 image.Image) image.Image {

	bounds := img1.Bounds()
	canvas := image.NewRGBA(bounds)
	draw.Draw(canvas, bounds, img1, image.Point{}, draw.Src)
	draw.Draw(canvas, bounds, img2, image.Point{}, draw.Over)
	return canvas
}

/*
	 func CreatePlayerImage(name, realm string, height, width int) {
		data := playerService.GetPlayerInfo(playerService.DefaultCtx(), name, realm)

		score := playerService.GetPlayerDungeonScore(playerService.DefaultCtx(), name, realm)
		bScore := playerService.GetPlayerBestDungeonScore(playerService.DefaultCtx(), name, realm)

		r := NewRating(width, height)
		r.drawRating(float64(score.Rating), bScore.Rating)

		info := NewInfo(width, height)
		info.Color(255, 255, 255, 255)

		cName := ColoredText{
			text:  data.Name,
			color: color.Black,
		}
		cRealm := ColoredText{
			text:  ServerConverter.SlugToName(data.Realm),
			color: color.Black,
		}

		info.NameAndRealm(cName, cRealm)
		info.EquipMentLevel(float32(data.ItemLevel))
		info.Class(
			ClassesConverter.GetClassByID(data.Class).Name,
			SpecializationConverter.ByID(data.Spec).Name)
		output, _ := os.Create("output.png")
		canvas := mergeImages(r.canvas, info.canvas)
		png.Encode(output, canvas)
	}
*/
var SpecToMap = map[int]string{
	263:  "talentbg-shaman-enhancement.jpg",
	270:  "talentbg-monk-mistweaver.jpg",
	66:   "talentbg-paladin-protection.jpg",
	255:  "talentbg-hunter-survival.jpg",
	256:  "talentbg-priest-discipline.jpg",
	268:  "talentbg-monk-brewmaster.jpg",
	72:   "talentbg-warrior-fury.jpg",
	252:  "talentbg-death-knight-unholy.jpg",
	259:  "talentbg-rogue-assassination.jpg",
	264:  "talentbg-druid-restoration.jpg",
	64:   "talentbg-mage-frost.jpg",
	62:   "talentbg-mage-arcane.jpg",
	65:   "talentbg-priest-holy.jpg",
	70:   "talentbg-paladin-retribution.jpg",
	71:   "talentbg-warrior-arms.jpg",
	73:   "talentbg-warrior-protection.jpg",
	253:  "talentbg-hunter-beast-mastery.jpg",
	254:  "talentbg-hunter-marksmanship.jpg",
	258:  "talentbg-priest-shadow.jpg",
	261:  "talentbg-rogue-subtlety.jpg",
	103:  "talentbg-druid-feral.jpg",
	104:  "talentbg-druid-guardian.jpg",
	105:  "talentbg-druid-restoration.jpg",
	257:  "talentbg-paladin-holy.jpg",
	63:   "talentbg-mage-fire.jpg",
	250:  "talentbg-death-knight-blood.jpg",
	251:  "talentbg-death-knight-frost.jpg",
	260:  "talentbg-rogue-outlaw.jpg",
	262:  "talentbg-shaman-elemental.jpg",
	265:  "talentbg-warlock-affliction.jpg",
	266:  "talentbg-warlock-demonology.jpg",
	269:  "talentbg-monk-windwalker.jpg",
	102:  "talentbg-druid-balance.jpg",
	577:  "talentbg-demon-hunter-havoc.jpg",
	581:  "talentbg-demon-hunter-vengeance.jpg",
	1467: "talentbg-evoker-devastation.jpg",
	1468: "talentbg-evoker-preservation.jpg",
	1473: "talentbg-evoker-augmentation.jpg",
}

var classToColor = []ColorRGB{
	{255, 255, 255},
	{199, 156, 110},
	{245, 140, 186},
	{170, 211, 114},
	{255, 244, 104}, // "Rogue",
	{240, 235, 224}, //"Priest",
	{196, 30, 58},   // "DeathKnight",
	{0, 112, 222},   // "Shaman",
	{105, 204, 240}, // "Mage",
	{135, 135, 237}, // "Warlock",
	{0, 255, 150},   // "Monk",
	{255, 125, 10},  // "Druid",
	{163, 48, 201},  // "DemonHunter",
	{0, 255, 150},   // "Evoker"}
}

type ColorRGB struct {
	R, G, B int
}

func CreatePlayerImage(name, realm string, height, width int) string {

	data := playerService.GetPlayerInfo(playerService.DefaultCtx(), name, realm)
	if data == nil {
		return ""
	}
	score := playerService.GetPlayerDungeonScore(playerService.DefaultCtx(), name, realm)
	bScore := playerService.GetPlayerBestDungeonScore(playerService.DefaultCtx(), name, realm)

	canvas := gg.NewContext(width, height)
	if err := canvas.LoadFontFace("./font/msyh.ttf", 40); err != nil {
		panic(err)
	}

	//whole background
	{
		bg_img, _ := gg.LoadImage("./Images/" + SpecToMap[data.Spec])
		canvas.DrawImage(bg_img, 87, 0)
		canvas.Fill()
	}

	//rating
	{
		//background
		{
			canvas.SetRGB255(110, 110, 110)
			canvas.DrawCircle(0, float64(height/2), float64(width/4))
			canvas.Fill()
		}
		//role rating
		{
			top := height/2 - 25
			canvas.SetRGB255(255, 255, 255)
			canvas.DrawString("角色分数：", 10, float64(top))
			w, _ := canvas.MeasureString("角色分数：")
			canvas.SetRGB255(255, 140, 0)
			canvas.DrawString(fmt.Sprintf("%.2f", score.Rating), w+5, float64(top))
		}
		// bNetBest Rating
		{
			top := height/2 + 25
			canvas.SetRGB255(255, 255, 255)
			canvas.DrawString("最高分数：", 10, float64(top))
			w, _ := canvas.MeasureString("最高分数：")
			canvas.SetRGB255(255, 140, 0)
			canvas.DrawString(fmt.Sprintf("%.2f", bScore.Rating), w+5, float64(top))
		}
		canvas.Fill()

	}

	// basic info
	{
		type packedValues struct {
			Name             string
			Value            string
			ColR, ColG, ColB int
		}

		col := classToColor[data.Class]
		values := []packedValues{
			{name, "[" + realm + "]", 255, 120, 122},

			{"职业：", ClassesConverter.GetClassByID(data.Class).Name, col.R, col.G, col.B},

			{"专精：", SpecializationConverter.ByID(data.Spec).Name, col.R, col.G, col.B},
			{"装等：", fmt.Sprintf("%d", data.ItemLevel), 255, 255, 0},
		}
		keyMaxStringWidth, _ := canvas.MeasureString(values[0].Name)
		valueMaxStringWidth, _ := canvas.MeasureString(values[0].Value)

		for _, v := range values {
			w, _ := canvas.MeasureString(v.Name)
			if w > keyMaxStringWidth {
				keyMaxStringWidth = w
			}
			w, _ = canvas.MeasureString(v.Value)
			if w > valueMaxStringWidth {
				valueMaxStringWidth = w
			}
		}

		infoTop := float64(height/4) + 20
		for i, v := range values {
			canvas.SetRGB255(255, 255, 255)
			canvas.DrawString(v.Name, float64(width/4), infoTop+float64(i*40))

			canvas.SetRGB255(v.ColR, v.ColG, v.ColB)
			canvas.DrawString(v.Value, keyMaxStringWidth+float64(width/4)+5, infoTop+float64(i*40))
		}

		/* canvas.SetRGB255(255, 255, 255)
		canvas.DrawString("角色名称：", float64(width/4), float64(height/4))
		w, _ := canvas.MeasureString("角色名称：")
		canvas.SetRGB255(255, 140, 0)
		canvas.DrawString("柯基丶", w+float64(width/4)+5, float64(height/4))

		canvas.SetRGB255(255, 255, 255)
		canvas.DrawString("职业：", float64(width/4), float64(height/4)+40)
		canvas.SetRGB255(255, 140, 0)
		canvas.DrawString("死亡骑士", float64(width/4)+w+5, float64(height/4)+40)

		canvas.SetRGB255(255, 255, 255)
		canvas.DrawString("专精：", float64(width/4), float64(height/4)+80)
		canvas.SetRGB255(255, 140, 0)
		canvas.DrawString("邪恶", float64(width/4)+w+5, float64(height/4)+80)

		canvas.SetRGB255(255, 255, 255)
		canvas.DrawString("装等：", float64(width/4), float64(height/4)+120)
		canvas.SetRGB255(255, 140, 0)
		canvas.DrawString("625.0", float64(width/4)+w+5, float64(height/4)+120) */
	}

	path := fmt.Sprintf("./userAvatar/%s-%s.png", name, realm)
	canvas.SavePNG(path)
	return path
}
