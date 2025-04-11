# [wow] folder usage introduce

## curseforge

- just a very simple downloader for download from [curseforge](https://www.curseforge.com/) which is an only way to
  download [wowop.io](https://wowop.io/) addons.

## wowAPI

- this folder is very interesting, it's a api list for download
  from [wowAPI](https://develop.battle.net/documentation/world-of-warcraft) which is a official API for World of
  Warcraft.
- by using these apis, we can get lots of games data which there is no way to get from cn server. it could also can be
  use for CN server

## wowCN

- an unofficial way to get player data from CN server, it's not stable and not recommended to use. maybe in the future
  it will be fixed by netease.
    - https://webapi.blizzard.cn all these data are from CN's player info (equipments, players game data etc).
    - the other is https://api.cc.163.com which I can get player's bnet id and role id (this is the only usage for this
      api)

## wowop

- a downloader & updater & parser for [wowop.io](https://wowop.io/) addons.
- due to this addon is write in lua, so lots of data are written in lua, so I need to parse these data to get the
  information I need. 