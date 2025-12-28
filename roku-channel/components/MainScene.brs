sub init()
    m.videoPlayer = m.top.findNode("videoPlayer")
    m.statusLabel = m.top.findNode("statusLabel")
    
    ' Set the HLS stream URL (your computer's local IP)
    streamUrl = "http://192.168.1.240:8080/stream.m3u8"
    
    ' Configure video content
    videoContent = createObject("RoSGNode", "ContentNode")
    videoContent.url = streamUrl
    videoContent.title = "RoseCast Stream"
    videoContent.streamformat = "hls"
    
    ' Set up the video player
    m.videoPlayer.content = videoContent
    m.videoPlayer.control = "play"
    m.videoPlayer.loop = true
    
    ' Observe player state
    m.videoPlayer.observeField("state", "onPlayerStateChange")
    m.videoPlayer.observeField("position", "onPositionChange")
    
    ' Set focus to video player
    m.videoPlayer.setFocus(true)
end sub

sub onPlayerStateChange()
    state = m.videoPlayer.state
    
    if state = "playing"
        m.statusLabel.text = "Streaming..."
        m.statusLabel.visible = false
    else if state = "buffering"
        m.statusLabel.text = "Buffering..."
        m.statusLabel.visible = true
    else if state = "error"
        m.statusLabel.text = "Error: Cannot connect to stream"
        m.statusLabel.visible = true
    else if state = "stopped"
        m.statusLabel.text = "Stream stopped"
        m.statusLabel.visible = true
    else if state = "finished"
        m.statusLabel.text = "Stream finished"
        m.statusLabel.visible = true
    end if
end sub

sub onPositionChange()
    ' Optional: handle position changes
end sub
