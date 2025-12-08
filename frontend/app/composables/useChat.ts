export const useChat = () => {
    const socket = ref<WebSocket | null>(null)
    const messages = ref<any[]>([])
    const isConnected = ref(false)

    const connect = () => {
        socket.value = new WebSocket('ws://localhost:8080/ws')

        socket.value.onopen = () => {
            isConnected.value = true
        }

        socket.value.onmessage = (event) => {
            const data = JSON.parse(event.data)
            messages.value.push(data)
        }

        socket.value.onclose = () => {
            console.log('切れた')
            isConnected.value = false
        }

        socket.value.onerror = (error) => {
            console.error('なんかエラー出とるえ', error)
        }
    }

    const sendMessage = (content: string , sender: string) => {
        if (socket.value && socket.value.readyState === WebSocket.OPEN) {
            const msg = {
                type: 'chat',
                content: content,
                sender: sender // 本来はログインユーザー名を入れるんやで
            }
            socket.value.send(JSON.stringify(msg))
        } else {
            console.warn('まだつながってへんわ')
        }
    }

    return {
        socket,
        messages,
        connect,
        sendMessage,
        isConnected
    }
}
