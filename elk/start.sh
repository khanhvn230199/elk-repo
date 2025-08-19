#!/bin/bash

echo "🚀 Starting ELK Stack..."

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker first."
    exit 1
fi

# Set vm.max_map_count for Elasticsearch (macOS/Linux)
if [[ "$OSTYPE" == "linux-gnu"* ]]; then
    echo "🔧 Setting vm.max_map_count for Elasticsearch..."
    sudo sysctl -w vm.max_map_count=262144
fi

# Start the stack
echo "📦 Starting containers..."
docker-compose up -d

# Wait for services to be ready
echo "⏳ Waiting for services to start..."
sleep 30

# Check service health
echo "🔍 Checking service health..."

# Check Elasticsearch
if curl -s http://localhost:9200 > /dev/null; then
    echo "✅ Elasticsearch is running at http://localhost:9200"
else
    echo "❌ Elasticsearch is not responding"
fi

# Check Kibana (might take longer to start)
if curl -s http://localhost:5601 > /dev/null; then
    echo "✅ Kibana is running at http://localhost:5601"
else
    echo "⏳ Kibana is still starting... (this may take a few minutes)"
fi

# Check Logstash ports
if nc -z localhost 5000 2>/dev/null; then
    echo "✅ Logstash TCP port 5000 is open"
else
    echo "❌ Logstash TCP port 5000 is not responding"
fi

echo ""
echo "🎉 ELK Stack startup complete!"
echo ""
echo "📊 Access URLs:"
echo "   • Elasticsearch: http://localhost:9200"
echo "   • Kibana:        http://localhost:5601"
echo "   • Logstash TCP:  localhost:5000"
echo "   • Logstash UDP:  localhost:5000"
echo ""
echo "📝 Test logging:"
echo "   echo '{\"message\": \"Test log\", \"level\": \"INFO\"}' | nc localhost 5000"
echo ""
echo "🛑 To stop: docker-compose down" 