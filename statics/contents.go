package statics

type Link struct {
  Label string
  URL string
}

type Contents struct {
  Name string
  SubTitle string
  ProfileImgPath string
  Links []Link
}

var contents = Contents{
  Name: "Keisuke Tanaka",
  SubTitle: "Software Developer",
  ProfileImgPath: "/public/media/portrait.jpeg",
  Links: []Link{
    {
      Label: "GitHub",
      URL: "https://github.com/kei0528",
    },
    {
      Label: "LinkedIn",
      URL: "https://www.linkedin.com/in/kei0528/",
    },
    {
      Label: "Mail",
      URL: "keisuketanaka97@gmail.com",
    },
  },
}

func GetContents() Contents {
  return contents
}
