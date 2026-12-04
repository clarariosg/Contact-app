#despliegue manual sin docker
ssh -i ~/.ssh/ssh-key-2026-11-20.key ubuntu@82.70.76.125
ssh arm1
GOOS=linux GOARCH=arm64 go build -o execution .
scp ./execution arm1:/home/ubuntu/servidor

#necesario para permitir conexiones al puerto 80 del servidor
sudo iptables -I INPUT -p tcp --dport 80 -j ACCEPT 


#despliegue con docker
docker --host ssh://arm1 compose up
docker --host ssh://arm1 container list