[33mcommit a3617e0b1114bd88437418d33168e5861d58aa95[m[33m ([m[1;36mHEAD -> [m[1;32mv2[m[33m)[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue May 13 12:55:23 2025 +0800

    make sync system to a darker way

[33mcommit 1a2be1cc38bfc3b4709d29cbd0ea2b908f288cf3[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue May 13 12:14:10 2025 +0800

    add global player sync

[33mcommit 3e29f9203971bfec9e3a85b72d451c6f29443b94[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon May 12 14:22:27 2025 +0800

    update player model to support store class , spec, race and other necessary content

[33mcommit bc4ac9487aa270998ae293b0e93ba00b0e3ca92d[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon May 12 13:35:27 2025 +0800

    fixed specializations can not request correctly

[33mcommit 18dce2a0548b70484c122c0352e16331dfe325eb[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon May 12 13:31:03 2025 +0800

    update player logic , to avoid null data will be stored in database

[33mcommit 0d4f5556ae2e007dfbc4bfeb26336f3d0a99b467[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon May 12 02:58:24 2025 +0800

    build api response

[33mcommit 5ca011e22625d7b4e0d5840c13ae164fa4c39637[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun May 11 17:58:46 2025 +0800

    rewrite PlayerPO method's logic, to fixed some times it will not be updated, decrease request time when update user's data

[33mcommit 58fd2f1bc1baade652faf6eb2393b696d5f9a9eb[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun May 11 15:52:04 2025 +0800

    add a preventer for sotre empty data to database

[33mcommit 278a4f75c16e56338a1cdd30fb4fc3c21a86c3b5[m[33m ([m[1;31morigin/v2[m[33m)[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun May 11 15:44:53 2025 +0800

    remove player searcher service and merge into character dao,fixed player service's needToUpdate method(this should be use Updated not LastLoginTime(fuck ai)

[33mcommit 4aadba9c85c5d6359a668bd3737119746dad937b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun May 11 03:27:10 2025 +0800

    update player service logic, now if user's last update time is larger than 8 hours, then when a new search op for it, it will be updated

[33mcommit 79d4eb02a9163fac9b85716f7e68b140d6e673a7[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun May 11 03:12:43 2025 +0800

    update top rating service's search methods

[33mcommit f05abbef9fb4cc3419072718131d3c7054a35a4c[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sat May 10 21:09:21 2025 +0800

    update service input and output to fx

[33mcommit f89625116f5596d40b4bba595c225360b53d4cd1[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sat May 10 18:35:57 2025 +0800

    change logger to Interface.Logger to import each modules

[33mcommit 80ec57dec77d0140b40974da249feff8c0a9967a[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sat May 10 17:59:43 2025 +0800

    add toprating and player_search service

[33mcommit 6e37a7162ab9b8c6ddeb189c19ba54e997671907[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri May 9 17:30:53 2025 +0800

    add middle ware and route manager for engine to make it can control these resources

[33mcommit 77094ab51c6b42474f3412816a211c98ed95d937[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri May 9 16:44:11 2025 +0800

    update template to support auto register

[33mcommit a9fe0ed885d286c94a04d90c5497a101a089e570[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri May 9 16:24:01 2025 +0800

    use a easier way to register dependency

[33mcommit 41e524ba2e377faa5daea6b952dda89d75aacf69[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri May 9 15:18:24 2025 +0800

    init dungeon service

[33mcommit 231205aa795b81ec644b2e3800ac6a92fd87794d[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri May 9 13:41:07 2025 +0800

    add scripts for debug and build , add player static and euipments support

[33mcommit 3b1e43b19484f0597972a4e330555dd17c787ed2[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 19:25:07 2025 +0800

    another useless update

[33mcommit 00f37033244e090d9cabf02715dc6a21a9b183e6[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 19:18:45 2025 +0800

    add tools description

[33mcommit a8a5cdf39f4d1ac0511cf8cca3e4122213de5bfc[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 18:25:04 2025 +0800

    add service creator with templates

[33mcommit 498d5afb12927b8daa5bed3786f326be692a940b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 18:03:15 2025 +0800

    remove v2

[33mcommit 499c8261939bbaebd4cb909edf0e6499ed8a6952[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 16:52:51 2025 +0800

    rename fxentry.go to fx_entry.go

[33mcommit 2aa61b587e10d7c92416e0ffb1533714bda5531e[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 16:42:38 2025 +0800

    use bluele/gcache to replace the original lru, add more layer for dto(but seems like so far this is not necessary....

[33mcommit 9b394aa39c30c538cd1189625030aca829556acf[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 16:18:42 2025 +0800

    import lru cache for player service reduce request from database and redis times

[33mcommit 0ed143de5febf7fcb60915e1c1baf1db63f9fe2b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 16:06:05 2025 +0800

    renamed all files

[33mcommit 47abaa38a587b9c6943d82c2bd567d7faa1c71a4[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 15:37:04 2025 +0800

    rewrite storage system, just let the dao to handle how to store these datas

[33mcommit 400ab6a4fd5a3fe12f55fe44e73c2aef55735e33[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 14:55:23 2025 +0800

    renamed dao to po

[33mcommit ce1b4926df36f40d5026188e146a504f58afd44b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 8 13:45:54 2025 +0800

    fixed storage's Has Method

[33mcommit 33890a15c1eba4b90b98926ea80d845710d31744[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 21:32:52 2025 +0800

    fixed the blizzard's specializations' api

[33mcommit 45313c2a12f500a32f94f38337c39a319bd3887a[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 20:28:29 2025 +0800

    rewrite the sqlTag Logic

[33mcommit c5c45d038c2a90d97ec078289d4282320e74d71a[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 17:35:31 2025 +0800

    split v2 from the master

[33mcommit 758f63ca2195682d34b73e950632b436cf693453[m[33m ([m[1;31morigin/master[m[33m, [m[1;31morigin/HEAD[m[33m, [m[1;32mmaster[m[33m)[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 17:22:35 2025 +0800

    update v2 routes register methods

[33mcommit cf45bf58ad91f79de92bf2b20cc12750c0b3f94c[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 16:22:27 2025 +0800

    finished the player's summary

[33mcommit be66ed8d9e58dbe5e88705c1e7587a26f9ddc336[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 15:50:58 2025 +0800

    fixed player's logic

[33mcommit 5fe8747e19f648a6d29ad40d257513fcf28411a8[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 15:39:33 2025 +0800

    add tags and jwt support

[33mcommit d4e98daa37434b4e1d1d046533c88bc560d7f81e[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 14:47:28 2025 +0800

    update v2 zap setting

[33mcommit 2df0b0abb71eb99b30c596b4483e470ce30a5329[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed May 7 13:11:21 2025 +0800

    add player collector for all players

[33mcommit 5c774cad3a7c61c7b358da7d5460900be7b83dab[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 1 16:55:35 2025 +0800

    prepare to working a new file system for futhure useage

[33mcommit be365b3ab0a5fc807ab4aea1b2c74aeb4efbf2c8[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu May 1 16:30:25 2025 +0800

    mv modules system/modules

[33mcommit 92e90c0d917caaf4a0fd5d4f3679cd3b441d36c9[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 30 19:43:54 2025 +0800

    a tiny update  for checking v2 service can work or not

[33mcommit b3484491efe360e0194d1a3782224f6b7d7cfedc[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu Apr 24 16:33:35 2025 +0800

    player short cut finished

[33mcommit e41598fa8b83fdc3fa8fd6d3587d82860afedd25[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 23 23:37:28 2025 +0800

    image serivce

[33mcommit ac8a4bd69f4c89405781d21820bc2ad8aa864b89[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 23 18:11:47 2025 +0800

    remove v1 simc Converters, add player dao to v2, update cn api's data handling

[33mcommit 2fbd7d95fc0f52f3ba33987c19a31a8572038e35[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 23 17:36:41 2025 +0800

    add context for remote request control

[33mcommit 3375881e835573cbef24616550db43901cbe3d89[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 23 17:11:26 2025 +0800

    finish the convert module

[33mcommit 77f7d9e5e41254f48528133e6a2dfbc89146ab8c[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 23 16:18:11 2025 +0800

    add colly for better request data result

[33mcommit 376dfcfa85f3e72e1cc6793dae3ea33d71a65a5b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 22 23:42:02 2025 +0800

    finish the user collector

[33mcommit 0dd1826a93a2adc69003183f8df97879538f0010[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 22 00:31:04 2025 +0800

    rewrite v1 UserCollector

[33mcommit 77cfda9a8f680b9672aebdef8df25bffa22e6902[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu Apr 17 16:30:50 2025 +0800

    update config and fxNew

[33mcommit 8af8c9af1160822ecb227275385e5eb053232569[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 16 17:19:54 2025 +0800

    update UserCollector

[33mcommit 7e5629b57991f11e495cee580b6d7ba77926c4e5[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 15 18:27:12 2025 +0800

    add blizzard api

[33mcommit ace118fe09091b3c0c429778fbe40485de3697f0[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 15 18:26:54 2025 +0800

    add blizzard api

[33mcommit d501cdd36dd7fb1e7618ffccc50fae3de26724df[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 15 17:25:56 2025 +0800

    emmm fx seems like so easy to use

[33mcommit 1d7a347e3bf65d75859133387033e1e74f7983a7[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon Apr 14 17:07:39 2025 +0800

    try to use fx to support di, I give up

[33mcommit 478a7aedd841e45810a1cb98701f223ebb8341b7[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon Apr 14 14:41:23 2025 +0800

    change wrong dependency name, update blizzard api

[33mcommit 805c3d3a7c815d8e0e88e308cdc76a3bb44de11b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon Apr 14 11:57:30 2025 +0800

    merge the tools to main app

[33mcommit 87a07239a46acf5bac0a95264cf8a79914ec0356[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri Apr 11 13:39:46 2025 +0800

    move the old server to v1 folder

[33mcommit 5b38db08493b45630b7a3e5757e4132c2dfbbd23[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri Apr 11 00:04:56 2025 +0800

    add a client pool

[33mcommit d1a89436e080c4c97aea9242901169da209298f3[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu Apr 10 19:06:59 2025 +0800

    start to build blizzard api v2

[33mcommit f037040744a4c9fe65fad882f87e84559c136598[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu Apr 10 15:37:44 2025 +0800

    service now can create automatically

[33mcommit 1b445faec9bf63c070fa06699b105e4a3773d306[m
Author: Thenecromance <1301151826@qq.com>
Date:   Thu Apr 10 15:11:34 2025 +0800

    add a simple log module which is based on zap.logger

[33mcommit 0c7fecc2ff6a25fea320f7069cbb9a16e670aa38[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 9 19:03:12 2025 +0800

    just using golang to create auto generated code support

[33mcommit c368114ab4da78f5bc04eb574bdbc52c50b0c64d[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 9 13:29:52 2025 +0800

    make the module and service auto load

[33mcommit 2ea510cd7416bb02dd56ab013640238aafad928c[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 9 11:14:42 2025 +0800

    update each modules file

[33mcommit 4f18b3c3a14096f73239edcd9ddc2d46d0cdeda5[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 8 18:04:19 2025 +0800

    update module

[33mcommit 99f6aa50bd7006518ab009cbbeef988eca27e41b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 8 15:27:59 2025 +0800

    update creator for module

[33mcommit 26e09580e0c5337f7bae8b94a8a0ca40b1ad6c52[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 8 14:39:17 2025 +0800

    update service creator tool

[33mcommit f8af45f14f9cbe8a212b4ce2c42abeb95d01e88a[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 8 14:11:12 2025 +0800

    update service creator with python

[33mcommit 42d83d98d61347f54444351a0648132137fbffa8[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 8 14:10:42 2025 +0800

    update service creator with python

[33mcommit 68556b1026b0b38be85b0f944a61453c8d8abb1c[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon Apr 7 15:56:53 2025 +0800

    update

[33mcommit 6d4df95ea89fe60d3de2b1c0656814c6e5d86157[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon Apr 7 15:12:03 2025 +0800

    add Module support and service suppoprt

[33mcommit cccf73bca857f95eb8131dabfc40964ca11f0cd5[m
Author: Thenecromance <1301151826@qq.com>
Date:   Mon Apr 7 14:29:35 2025 +0800

    start to working on v2 with template

[33mcommit 9b426de9dfd2322d3a0409ad48f2be0ffa64a5cd[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 2 19:37:50 2025 +0800

    start to working on v2

[33mcommit e167afbfa0d3858d9374e5b43e2287bca74424e1[m
Author: Thenecromance <1301151826@qq.com>
Date:   Wed Apr 2 14:36:45 2025 +0800

    add a name-realm collector from WCL

[33mcommit 2058dbacee703e4a9a53a5c9fcaf8a2ebeb971b6[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 1 11:51:24 2025 +0800

    add a tool for getting all players' record

[33mcommit 62e4da0e0ae3b2e78692e0cdbe33c66cb5743397[m
Author: Thenecromance <1301151826@qq.com>
Date:   Tue Apr 1 00:23:22 2025 +0800

    add rate limiter for request remote server

[33mcommit db46c33df0c4bd17bc20d07f4a9220ecf986fe82[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun Mar 23 20:30:28 2025 +0800

    temp remove gorm error

[33mcommit 3badb05a4f02ac9938c011c0ab00aeee080ecd6f[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun Mar 23 20:20:47 2025 +0800

    add black list operation response

[33mcommit ad533043c6bd82297a044f12dac072d3ac50f1c4[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun Mar 23 19:18:20 2025 +0800

    add a case prevent the null panic

[33mcommit 3dfa4b9cab7fa83e843194c3e8454361e24f74e0[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun Mar 23 16:26:48 2025 +0800

    add user Tag

[33mcommit e720d3e32118fb67dc441d7aaa67c462fcb403af[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sun Mar 23 01:28:26 2025 +0800

    update black list system

[33mcommit 5b37dab027eb9244a3da3bbc4acc217ab24edab2[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sat Mar 22 21:25:06 2025 +0800

    update black list service

[33mcommit 278df563beb6a2d8c3ddb223c2627c982b696e2b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sat Mar 22 19:13:15 2025 +0800

    fucking idiots again, add hero link to response

[33mcommit 1d634a949ab02fff103a9d179cfcb351c324158b[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sat Mar 22 18:38:50 2025 +0800

    change black list to restful API

[33mcommit 52e928bf7487329d895e0da46d978136fde4cde1[m
Author: Thenecromance <1301151826@qq.com>
Date:   Sat Mar 22 16:57:49 2025 +0800

    fixed player's respnse

[33mcommit 2988f4693f1f15571f981b82c4cee562555cfe91[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri Mar 21 17:39:45 2025 +0800

    fixed player's equipment data parse error

[33mcommit ac5a9fb560c7f2a91b050339c08eeb29a6a60cd7[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri Mar 21 17:26:54 2025 +0800

    invalid uuid now system will not sign new token for them

[33mcommit dcd48e6c0201375e97258390589461af8ee23529[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri Mar 21 17:13:57 2025 +0800

    update

[33mcommit 1ccc9e89e2bb7203453d71e002a0f16009ea5513[m
Author: Thenecromance <1301151826@qq.com>
Date:   Fri Mar 21 16:38:06 2025 +0800

    Split Server and Client to 2 project
