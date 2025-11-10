package csv_plugin

import (
	"context"
	"encoding/json"
	"reflect"
	"time"

	"github.com/redpanda-data/benthos/v4/public/service"
)

type CSVOutput struct {
	FullFilePath   string
	node           nodeDef
	timeout        time.Duration
	TotalRow       int
	HeaderRow      int
	TriggerOrder   int
	TriggerColumn  int
	OldColumnValue any
	log            *service.Logger
}
type nodeDef struct {
	ID        int
	Name      string
	Group     string
	Origin    string
	Historian string
	SiteName  string
	DataType  string
	SubGroup  string
	AssetName string
}

var CSVConfigSpec = service.NewConfigSpec().
	Summary("Creates an CSV output").
	Field(service.NewStringField("full_file_path").Description("Full path of the file including the filename and extension")).
	Field(service.NewStringField("node").Description("List of nodes like DB,group etc")).
	Field(service.NewIntField("header_row").Description("Row number where csv header srarts").Default(7)).
	Field(service.NewIntField("trigger_column").Description("Trigger column number which data we have to use as trigger data").Default(3)).
	Field(service.NewStringField("trigger_order").Description("Trigger row order - ASC mean next row from header row and DESC mean last row in the csv").Default("ASC")).
	Field(service.NewIntField("timeout").Description("The timeout duration in seconds for connection attempts and read requests.").Default(10))

func newCSVoutput(conf *service.ParsedConfig, mgr *service.Resources) (service.BatchInput, error) {

	header_row, err := conf.FieldInt("header_row")
	if err != nil {
		return nil, err
	}

	timeoutInt, err := conf.FieldInt("timeout")
	if err != nil {
		return nil, err
	}
	trigger_column, err := conf.FieldInt("trigger_column")
	if err != nil {
		return nil, err
	}
	full_file_path, err := conf.FieldString("full_file_path")
	if err != nil {
		return nil, err
	}
	node, err := conf.FieldString("node")
	if err != nil {
		return nil, err
	}
	trigger_order, err := conf.FieldString("trigger_order")
	if err != nil {
		return nil, err
	}
	n, err := ParseNodeDef(node)
	if err != nil {
		return nil, err
	}
	/* if len(file) != len(node) {
		return nil, errors.New("the number of files must match the number of nodes")
	} */
	m := &CSVOutput{
		HeaderRow:     header_row,
		FullFilePath:  full_file_path,
		TriggerOrder:  getTriggerRowOrder(trigger_order),
		TriggerColumn: trigger_column,
		node:          n,
		log:           mgr.Logger(),
		timeout:       time.Duration(timeoutInt) * time.Second,
	}

	return service.AutoRetryNacksBatched(m), nil
}

func init() {
	// Register our new output plugin
	err := service.RegisterBatchInput(
		"csv_trigger", CSVConfigSpec,
		func(conf *service.ParsedConfig, mgr *service.Resources) (service.BatchInput, error) {
			mgr.Logger().Infof("Created & maintained by the BGRI ")
			return newCSVoutput(conf, mgr)
		})
	if err != nil {
		panic(err)
	}
}
func (g *CSVOutput) ReadBatch(ctx context.Context) (service.MessageBatch, service.AckFunc, error) {

	msgs := service.MessageBatch{}

	line, triggerValue, err := g.getLastLineFromAbsPath(g.FullFilePath)
	if err != nil {
		return nil, func(ctx context.Context, err error) error {
			return nil // Acknowledgment handling here if needed
		}, err
	}
	if !reflect.DeepEqual(g.OldColumnValue, triggerValue) {
		msgs = append(msgs, g.createMessageFromValue(line, g.node, triggerValue))
		g.OldColumnValue = triggerValue
	}

	//log.Println(line)

	return msgs, func(ctx context.Context, err error) error {
		return nil // Acknowledgment handling here if needed
	}, nil
}
func (g *CSVOutput) createMessageFromValue(lastline map[string]any, node nodeDef, value any) *service.Message {

	//log.Println(string(line))

	if node.Group != "" {
		lastline["group"] = node.Group
	}
	if node.SubGroup != "" {
		lastline["subGroup"] = node.SubGroup
	}
	if node.Historian != "" {
		lastline["historian"] = node.Historian
	}
	if node.Origin != "" {
		lastline["origin"] = node.Origin
	}
	if node.Name != "" {
		lastline["name"] = node.Name
	}
	if node.Name != "" {
		lastline["site"] = node.SiteName
	}
	if node.Name != "" {
		lastline["assetName"] = node.AssetName
	}
	lastline["value"] = value
	line, err := json.Marshal(lastline)
	if err != nil {
		g.log.Error(err.Error())
		return nil
	}
	message := service.NewMessage(line)

	message.MetaSet("group", node.Group)
	message.MetaSet("subGroup", node.SubGroup)
	message.MetaSet("historian", node.Historian)
	message.MetaSet("origin", node.Origin)
	message.MetaSet("name", node.Name)
	message.MetaSet("site", node.SiteName)
	message.MetaSet("assetName", node.AssetName)
	//message.MetaSet("value", lastline)

	return message
}

func (g *CSVOutput) Connect(ctx context.Context) error {
	g.TotalRow = 0

	return nil
}
func (g *CSVOutput) Close(ctx context.Context) error {

	return nil
}
