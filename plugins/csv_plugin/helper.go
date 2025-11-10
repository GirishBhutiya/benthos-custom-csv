package csv_plugin

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

var (
	HT_DESC = 1
	HT_ASC  = 0
)

func (g *CSVOutput) getLastLineFromAbsPath(filepath string) (map[string]any, any, error) {
	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println("Error:", err)
		return nil, 0, err
	}
	defer file.Close()

	return g.getLastLineFromFile(file)
}
func (g *CSVOutput) getLastLineFromFile(ir io.Reader) (map[string]any, any, error) {
	csvReader := csv.NewReader(ir)
	all, err := csvReader.ReadAll()
	if err != nil {
		log.Println(err)
	}
	var triggerValue any
	if len(all) > 1 {
		headers := all[g.HeaderRow]
		if g.TriggerOrder == HT_DESC {
			lastLine := all[len(all)-1]
			if len(headers) != len(lastLine) {
				return nil, 0, errors.New("headers and records are not the same length")
			}
			recordMap := make(map[string]any)
			for i, hdr := range headers {
				recordMap[hdr] = lastLine[i]
				if i == g.TriggerColumn {
					triggerValue = lastLine[i]
				}
			}
			if f, ok := ir.(*os.File); ok {
				f.Close()
			}
			return recordMap, triggerValue, nil
		} else {
			nextLine := all[g.HeaderRow+1]
			if len(headers) != len(nextLine) {
				return nil, 0, errors.New("headers and records are not the same length")
			}
			recordMap := make(map[string]any)
			for i, hdr := range headers {
				recordMap[hdr] = nextLine[i]
				if i == g.TriggerColumn {
					triggerValue = nextLine[i]
				}
			}
			if f, ok := ir.(*os.File); ok {
				f.Close()
			}
			return recordMap, triggerValue, nil
		}
	} else {
		if f, ok := ir.(*os.File); ok {
			f.Close()
		}
		return nil, 0, errors.New("no data")
	}
	/* defer func() {
		if f, ok := ir.(*os.File); ok {
			f.Close()
		}
	}() */
}

func ParseNodeDef(subscription string) (nodeDef, error) {

	var nodeMap map[string]any
	var node nodeDef
	err := json.Unmarshal([]byte(subscription), &nodeMap)
	if err != nil {
		log.Println(err)
		return node, err
	}

	name, ok := nodeMap["name"].(string)
	if !ok {
		return node, fmt.Errorf("name is not a string")
	}
	node.Name = name
	node.Group, ok = nodeMap["group"].(string)
	if !ok {
		return node, fmt.Errorf("group is not a string")
	}
	node.SubGroup, ok = nodeMap["subGroup"].(string)
	if !ok {
		return node, fmt.Errorf("subGroup is not a string")
	}
	node.Origin, ok = nodeMap["origin"].(string)
	if !ok {
		return node, fmt.Errorf("origin is not a string")
	}
	node.Historian, ok = nodeMap["historian"].(string)
	if !ok {
		return node, fmt.Errorf("historian is not a string")
	}
	node.AssetName, ok = nodeMap["assetName"].(string)
	if !ok {
		return node, fmt.Errorf("assetName is not a string")
	}
	node.SiteName, ok = nodeMap["site"].(string)
	if !ok {
		return node, fmt.Errorf("site is not a string")
	}
	return node, nil

}

func getTriggerRowOrder(orderStr string) int {
	if orderStr == "DESC" {
		return HT_DESC
	}
	return HT_ASC
}
