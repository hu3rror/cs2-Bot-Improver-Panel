# Third-party notices

## CS2 knife images

The PNG files in `data/knives/` are official Counter-Strike 2 base weapon item images from Valve Corporation. They are not original works of this repository and are not covered by this repository's source-code license. All rights belong to Valve Corporation.

The images were verified against the official Steam CDN base weapon image URLs. `526.png` uses the current Steam Economy CDN image; the other 19 files are byte-identical to the official Steam CDN base weapon images listed below.

| File | Weapon asset | Source URL |
| --- | --- | --- |
| `500.png` | weapon_bayonet | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_bayonet.515de291204d6d896724d9fbb6856fcc6054a787.png |
| `503.png` | weapon_knife_css | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_css.0b33071c28c02e6f19e363dc9a838566c6557389.png |
| `505.png` | weapon_knife_flip | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_flip.ebfc00735792b1e2947b30a321a07215dae8ceed.png |
| `506.png` | weapon_knife_gut | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_gut.1d53007384970e8eaf28448312777683fd633a79.png |
| `507.png` | weapon_knife_karambit | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_karambit.8b491b581a4b9c7b5298071425f2b29a39a2a12f.png |
| `508.png` | weapon_knife_m9_bayonet | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_m9_bayonet.1a55109e0c88792e5d56ea04dc1f676e44f9dec2.png |
| `509.png` | weapon_knife_tactical | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_tactical.7621bbad70410deb629d60ed98ef248dac525356.png |
| `512.png` | weapon_knife_falchion | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_falchion.adcc43a018fd4fe315dbdbc7960cfc52c5d63e3e.png |
| `514.png` | weapon_knife_survival_bowie | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_survival_bowie.01addb54d400815308b1d312290594a3177dd55f.png |
| `515.png` | weapon_knife_butterfly | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_butterfly.794147e84a4e9426202d45145910cbb007797ce5.png |
| `516.png` | weapon_knife_push | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_push.13f409f23e653107c90711e5ab258b52b187ff6a.png |
| `517.png` | weapon_knife_cord | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_cord.073b5fa991a256ec2264b1c1c581401631eb51cb.png |
| `518.png` | weapon_knife_canis | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_canis.ae03aed81864dc2ee1e1118bb973418f910098ac.png |
| `519.png` | weapon_knife_ursus | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_ursus.34ecda985c12503df5b88e9bda1826f61cc9e80a.png |
| `520.png` | weapon_knife_gypsy_jackknife | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_gypsy_jackknife.1a7e57791fa9383cce67d5915ffc442c7de2694a.png |
| `521.png` | weapon_knife_outdoor | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_outdoor.fdb3ce5ceef1584781759ef5a7bd6f819bf12e9b.png |
| `522.png` | weapon_knife_stiletto | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_stiletto.1aefe4ca0e433fc8c3f924ba362283e0666b5f8d.png |
| `523.png` | weapon_knife_widowmaker | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_widowmaker.a0842ad04cda9292483b8896d1dcdaffac9c2e5e.png |
| `525.png` | weapon_knife_skeleton | https://media.steampowered.com/apps/730/icons/econ/weapons/base_weapons/weapon_knife_skeleton.1fc401a844008bcaa89f8381cbe7b550a051609d.png |
| `526.png` | weapon_knife_kukri | https://community.akamai.steamstatic.com/economy/image/i0CoZ81Ui0m-9KwlBY1L_18myuGuq1wfhWSaZgMttyVfPaERSR0Wqmu7LAocGJKz2lu_XuWbwcuyMESA4Fdl-4nnpU7iQA3-kKnr8ytd6s2lfa9_Kb6VXmPGwuogsbNvSyi3zR4jsTnQztyqdS6QP1IoXpoiEeAC5Be5l9CxKaq8sIvgdE5J |

## Inventory Simulator (Local skin plugin)

The Panel bundles a fixed Inventory Simulator v3.8.4 plugin archive built from the Panel fork of the upstream project, with one Panel-local startup fix on top of upstream tag 3.8.4. `Load()` now loads `inventories.json` directly on initial startup and keeps connected-player refresh only for hot reload. This avoids calling `Utilities.GetPlayers()` before CS2 globals are initialized, which made CounterStrikeSharp fail to load the plugin when the inventory file existed at startup.

- Version: 3.8.4
- Upstream repository: https://github.com/ianlucas/cs2-css-inventory-simulator
- Upstream release tag: 3.8.4
- Upstream release source commit: 0fa7549f2bb84c9bc07d0762eb2e23c2f8425df6
- Evaluated upstream main commit: 22d6c4272e13f6ea5e64e492b5ffe37f64089b0e (not part of the built artifact)
- Fork repository: https://github.com/hu3rror/cs2-css-inventory-simulator
- Fork branch / tag: panel-local / panel-local-v3.8.4
- Patch commit: e0b8d56a5b0aa1d086abbc463711f63142064188
- Artifact commit: 147b1cab1c68409f208bbc9b8b0f801046262300 (fork commit that adds the fixed archive)
- Provenance commit: ce001285537f503a77daf07dc8e835f7dcc34d2a (fork branch HEAD and dereferenced tag; records the fork provenance JSON)
- Archive: `InventorySimulator-v3.8.4.zip` (78012 bytes)
- SHA-256: `934fc6714d6d8b3ac34a81760e825025904eeafb4ee18359bbaa5b04047e42c4`
- License: MIT (`License.txt`, SHA-256 `6a86b76d8990a9ea81a839d4426971831e34a4413ce9aa50ad052b1c21e638c8`)

The upstream license is bundled at `internal/core/local_skin_plugin/License.txt` and redistributed with the payload.

Inventory Simulator is licensed under the MIT License:

```text
MIT License

Copyright (c) 2024 - present Ian Lucas

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

Valve icons and game data are not covered by the Inventory Simulator MIT License. All rights to Valve Corporation content remain with Valve Corporation.
