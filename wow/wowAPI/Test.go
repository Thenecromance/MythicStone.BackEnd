package wowAPI

import (
	"os"
)

func Test() {
	buf := apiProfile("/profile/wow/character/zuljin/phluxyx")
	os.WriteFile("1.json", buf, 0644)
	//log.Debug(string(buf))

	buf = apiProfile("/profile/wow/character/zuljin/phluxyx/character-media")
	os.WriteFile("character-media.json", buf, 0644)
	buf = apiProfile("/profile/wow/character/zuljin/phluxyx/specializations")
	os.WriteFile("specializations.json", buf, 0644)

	buf = apiProfile("/profile/wow/character/zuljin/phluxyx/equipment")
	os.WriteFile("equipment.json", buf, 0644)

	buf = apiProfile("/wow/character/zuljin/phluxyx/soulbinds")
	os.WriteFile("soulbinds.json", buf, 0644)

}
