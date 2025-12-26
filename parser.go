package php_parser

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

type PHPDeserializer struct {
	data  string
	index int
}

func ParsePHPSerialized(data string, dest any) error {
	parser := &PHPDeserializer{data: data, index: 0}

	resultRaw, err := parser.parseNext()
	if err != nil {
		return err
	}

	result, err := json.Marshal(resultRaw)
	if err != nil {
		return err
	}

	if err = json.Unmarshal(result, dest); err != nil {
		return err
	}
	return nil
}

func (p *PHPDeserializer) parseNext() (interface{}, error) {
	if p.index >= len(p.data) {
		return nil, errors.New("unexpected end of data")
	}
	switch p.data[p.index] {
	case 'a':
		return p.parseArray()
	case 's':
		return p.parseString()
	case 'i':
		return p.parseInt()
	case 'b':
		return p.parseBool()
	case 'd':
		return p.parseFloat()
	case 'N':
		p.index += 2
		return nil, nil
	case 'O':
		return p.parseObject()
	default:
		return nil, fmt.Errorf("unknown type at index %d: %c", p.index, p.data[p.index])
	}
}

func (p *PHPDeserializer) parseArray() (map[string]interface{}, error) {
	re, err := regexp.Compile(`a:(\d+):{`)
	if err != nil {
		return nil, err
	}
	match := re.FindStringSubmatch(p.data[p.index:])
	if match == nil {
		return nil, errors.New("invalid array format")
	}
	p.index += len(match[0])

	count, err := strconv.Atoi(match[1])
	if err != nil {
		return nil, err
	}
	result := make(map[string]interface{})

	for i := 0; i < count; i++ {
		key, err := p.parseNext()
		if err != nil {
			return nil, err
		}

		value, err := p.parseNext()
		if err != nil {
			return nil, err
		}

		result[fmt.Sprintf("%v", key)] = value
	}

	if p.index < len(p.data) && p.data[p.index] == '}' {
		p.index++
	}
	return result, nil
}

func (p *PHPDeserializer) parseString() (string, error) {
	re, err := regexp.Compile(`s:(\d+):"`)
	if err != nil {
		return "", err
	}
	match := re.FindStringSubmatch(p.data[p.index:])
	if match == nil {
		return "", errors.New("invalid string format")
	}
	p.index += len(match[0])

	length, err := strconv.Atoi(match[1])
	if err != nil {
		return "", err
	}
	if p.index+length >= len(p.data) {
		return "", errors.New("string out of range")
	}

	value := p.data[p.index : p.index+length]
	p.index += length + 2
	return value, nil
}

func (p *PHPDeserializer) parseInt() (int, error) {
	re, err := regexp.Compile(`i:(-?\d+);`)
	if err != nil {
		return 0, err
	}
	match := re.FindStringSubmatch(p.data[p.index:])
	if match == nil {
		return 0, errors.New("invalid integer format")
	}
	p.index += len(match[0])
	return strconv.Atoi(match[1])
}

func (p *PHPDeserializer) parseFloat() (float64, error) {
	re, err := regexp.Compile(`d:([-+]?\d*\.\d+);`)
	if err != nil {
		return 0, err
	}
	match := re.FindStringSubmatch(p.data[p.index:])
	if match == nil {
		return 0, errors.New("invalid float format")
	}
	p.index += len(match[0])
	return strconv.ParseFloat(match[1], 64)
}

func (p *PHPDeserializer) parseBool() (bool, error) {
	if p.index+3 > len(p.data) || p.data[p.index] != 'b' || p.data[p.index+1] != ':' {
		return false, errors.New("invalid boolean format")
	}

	value := p.data[p.index+2] == '1'
	p.index += 4
	return value, nil
}

func (p *PHPDeserializer) parseObject() (interface{}, error) {
	re, err := regexp.Compile(`O:(\d+):"([^"]+)":(\d+):{`)
	if err != nil {
		return nil, err
	}
	match := re.FindStringSubmatch(p.data[p.index:])
	if match == nil {
		return nil, errors.New("invalid object format")
	}
	p.index += len(match[0])

	propertyCount, err := strconv.Atoi(match[3])
	if err != nil {
		return nil, err
	}

	for i := 0; i < propertyCount; i++ {
		_, err := p.parseNext()
		if err != nil {
			return nil, err
		}
		_, err = p.parseNext()
		if err != nil {
			return nil, err
		}
	}

	if p.index < len(p.data) && p.data[p.index] == '}' {
		p.index++
	}

	return nil, nil
}
