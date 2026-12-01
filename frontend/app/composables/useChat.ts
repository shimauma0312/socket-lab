export const useChat = () => {
    const socket = ref<WebSocket | null>(null)
    const messages = ref<any[]>([])
    const isConnected = ref(false)

    const currentUser = ref<{ id: number, usermame: string } | null>(null)

    const fetchUser = async () => {
        const { data, error } = await useFetch('http://localhost:18080/api/me', {
            credentials: 'include'
        })

        if (data.value) {
            currentUser.value = data.value as any
        } else if (error.value) {
            console.error('ユーザー取得失敗', error.value)
        }
    }

    const connect = async () => {

        await fetchUser()

        if (!currentUser.value) {
            console.warn('ログインしてへん')
            return
        }

        socket.value = new WebSocket('ws://localhost:18080/ws')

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
            console.error('なんかエラー出とえ', error)
        }
    }

    const sendMessage = (content: string, sender: string) => {
        if (socket.value && socket.value.readyState === WebSocket.OPEN) {
            const msg = {
                type: 'chat',
                content: content,
                sender: sender // 本来はログインユーザー名を入れるんやで
            }
            socket.value.send(JSON.stringify(msg))
        } else {
            console.warn('接続されてません')
        }
    }

    return {
        socket,
        messages,
        connect,
        sendMessage,
        isConnected,
        currentUser
    }
}
