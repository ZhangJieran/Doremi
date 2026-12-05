package play

import (
	"os/exec"
	"fmt"
)




type Instrumentalist struct {
/*
	目前这个类 MusicEngine 只能是 flusynth
*/
	MusicEngine string   // 转换MIDI为.wav文件的可执行程序,传地址
	SoundFonts []string	 // 音色库,多个,存这些音色库的地址
	Hz int				 // 采样率
	volume float64			 // 音量[0,1]
}

func (i *Instrumentalist) expandSoundFont() (cmd string) {
/*
	将 i.SoundFont 展开成符合 flusynth 命令的形式,即：
	-o synth.soundfont-count=2 ^
  	-o synth.soundfont1="C:\...\MuseScore_General.sf3" ^
	-o synth.soundfont2="C:\...\其他音色.sf3"
*/
	cmd = fmt.Sprintf( "-o synth.soundfront-count=%d",len(i.SoundFonts) )

	for index,SoundFront := range i.SoundFonts {
		var Tmp string = fmt.Sprintf("-o synth.soundfont%d=%s",index+1,SoundFront)
		cmd += " " + Tmp
	}
	return cmd
}


func (i *Instrumentalist) Play(MIDI string, Output string) (err error) {
/*
	传入MIDI文件路径,转为.wav文件 输出路径为Output
	先把音色库切片展开拼成字符串
	TODO:这里先默认运行环境是windows,其他环境以后再处理

	运行fluidsynth命令：
	<fluidsynth.exe文件路径>
	-n
	-a file
	-F <.wav文件输出路径>
	-r <采样率,一般是44100>
	-g <音量大小[0,1]>
	-o <SoudFont音色库>
	<.mid文件>
*/
	pwsh := exec.Command(
		"powershell",
		i.MusicEngine,
		"-n -a file",
		fmt.Sprintf("-F %s",Output),
		fmt.Sprintf("-r %d",i.Hz),
		fmt.Sprintf("-g %f",i.volume),
		i.expandSoundFont(),
		MIDI,
	)
	// 启动命令
	if err:=pwsh.Run();err!=nil {
		return fmt.Errorf("Command Is Invalid %w",err)
	}
	return nil
}
