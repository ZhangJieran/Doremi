package play

import (
	"fmt"
	"os/exec"
)

type Instrumentalist struct {
	/*
		目前这个类 MusicEngine 只能是 flusynth
	*/
	MusicEngine string   // 转换MIDI为.wav文件的可执行程序,传地址
	SoundFonts  []string // 音色库,多个,存这些音色库的地址
	Hz          int      // 采样率
	Volume      float64  // 音量[0,1]
}

func (i *Instrumentalist) expandSoundFont() (cmdArgs string) {
	/*
	   	将 i.SoundFont 展开成符合 flusynth 命令的形式,即：
	   	-o synth.soundfont-count=2 ^
	     	-o synth.soundfont1="C:\...\MuseScore_General.sf3" ^
	   	-o synth.soundfont2="C:\...\其他音色.sf3"
	*/
	for _,sf:=range i.SoundFonts{
		cmdArgs += sf + " "
	}
	return cmdArgs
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
		<SoudFont音色库>
		<.mid文件>
	*/
	
	// 处理根据fluidsynth命令构建exec.Command的参数
	// SoundFont是[]string 需要展开,并且其后还有参数MIDI
	args := []string{
		"-n", 
		"-a", "file",
		"-F", Output,
		"-r", fmt.Sprintf("%d", i.Hz),
		"-g", fmt.Sprintf("%f", i.Volume),
	}
	args = append(args, i.SoundFonts...)
	args = append(args, MIDI)


	cmd := exec.Command(i.MusicEngine,args...)
	// 启动命令
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Command Is Invalid %w", err)
	}
	return nil
}
