"""Build original demo data, the original five-by-seven digit font and scenery zip."""
from pathlib import Path
from zipfile import ZipFile
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen

dir=Path(__file__).resolve().parents[1]/'web'/'sample'
with ZipFile(dir/'landscape.zip','w') as z:
    for path,title in [('coast.png','海岸公路.png'),('sunset.png','橘色日落.png'),('summer.jpg','夏日山居.jpg'),('moon.webp','星月湖畔.webp')]:
        z.write(dir/path,title)
(dir/'guide.txt').write_text('海边旅行清单\n\n出发前\n□ 查询潮汐与天气\n□ 下载离线地图\n□ 给相机和移动电源充电\n\n装进行李\n□ 防晒衣、遮阳帽和太阳镜\n□ 水壶、干毛巾、便携垃圾袋\n□ 换洗衣物、防水袋和凉鞋\n\n旅行后\n□ 清理随身垃圾\n□ 备份照片\n',encoding='utf-8-sig',newline='\n')
(dir/'sea.css').write_text(':root {\n  --sky: #91d3ff;\n  --sea: #2074eb;\n  --foam: #f7fbff;\n  --grass: #83c54d;\n  --sand: #ffce54;\n}\n',encoding='utf8',newline='\n')
(dir/'sky.json').write_text('{"morning":"#ffc09b","noon":"#92d5ff","evening":"#fd9475","night":"#273579"}\n',encoding='utf8',newline='\n')
(dir/'sun.csv').write_text('日期,天气,日照小时数（示例）\n7月1日,晴,9.2\n7月2日,多云,5.5\n7月3日,雨,0.8\n7月4日,晴,10.3\n',encoding='utf-8-sig',newline='\n')
digits=[[14,17,19,21,25,17,14],[4,12,4,4,4,4,14],[14,17,1,6,8,16,31],[30,1,1,14,1,1,30],[2,6,10,18,31,2,2],[31,16,16,30,1,1,30],[14,16,16,30,17,17,14],[31,1,2,4,8,8,8],[14,17,17,14,17,17,14],[14,17,17,15,1,1,14]]
font=FontBuilder(1000,isTTF=True)
glyphs={}
for i,pattern in enumerate([[],[]]+digits):
    p=TTGlyphPen(None)
    for r,row in enumerate(pattern):
        for c in range(5):
            if row & (16>>c):
                x,y=c*100,600-r*100
                p.moveTo((x,y));p.lineTo((x,y+100));p.lineTo((x+100,y+100));p.lineTo((x+100,y));p.closePath()
    glyphs[['.notdef','space'][i] if i<2 else f'd{i-2}']=p.glyph()
font.setupGlyphOrder(list(glyphs))
font.setupCharacterMap({32:'space',**{48+i:f'd{i}' for i in range(10)}})
font.setupGlyf(glyphs)
font.setupHorizontalMetrics({g:(600,0) for g in glyphs})
font.setupHorizontalHeader(ascent=800,descent=-200)
font.setupNameTable({'familyName':'Pixel Digits','styleName':'Regular','psName':'PixelDigits-Regular','fullName':'Pixel Digits Regular'})
font.setupOS2(sTypoAscender=800,sTypoDescender=-200,usWinAscent=800,usWinDescent=200)
font.setupPost()
font.save(dir/'digits.ttf')
