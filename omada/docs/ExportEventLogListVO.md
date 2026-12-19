# ExportEventLogListVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayColumns** | Pointer to **[]string** | Displayed column keys when mode &#x3D; 1. | [optional] 
**EndTime** | Pointer to **int64** | End of the log export time range. The value is a UNIX timestamp. unit: millisecond | [optional] 
**Filters** | Pointer to **map[string]map[string]interface{}** | Current list filters, used to rebuild the full result set when selectAll is true. The map key is a filterable field name; the map value is the filter condition. | [optional] 
**Format** | **int32** | Export file format. 0: CSV; 1: XLSX. | 
**LogIds** | Pointer to **[]string** | Log IDs to export when selectAll is false, or log IDs to exclude when selectAll is true. | [optional] 
**Mode** | **int32** | Export column mode. 0: all columns, 1: current display columns, 2: default columns. | 
**SearchKey** | Pointer to **string** | Search keyword used to filter event logs. | [optional] 
**SelectAll** | Pointer to **bool** | Whether to export all logs matching the filters and exclude logIds; when false, export only logIds. | [optional] 
**Sorts** | Pointer to **map[string]string** | Sort rules in key/value form. The map key is a sortable field name; the map value is asc or desc. | [optional] 
**StartTime** | Pointer to **int64** | Start of the log export time range. The value is a UNIX timestamp. unit: millisecond | [optional] 

## Methods

### NewExportEventLogListVO

`func NewExportEventLogListVO(format int32, mode int32, ) *ExportEventLogListVO`

NewExportEventLogListVO instantiates a new ExportEventLogListVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewExportEventLogListVOWithDefaults

`func NewExportEventLogListVOWithDefaults() *ExportEventLogListVO`

NewExportEventLogListVOWithDefaults instantiates a new ExportEventLogListVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayColumns

`func (o *ExportEventLogListVO) GetDisplayColumns() []string`

GetDisplayColumns returns the DisplayColumns field if non-nil, zero value otherwise.

### GetDisplayColumnsOk

`func (o *ExportEventLogListVO) GetDisplayColumnsOk() (*[]string, bool)`

GetDisplayColumnsOk returns a tuple with the DisplayColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayColumns

`func (o *ExportEventLogListVO) SetDisplayColumns(v []string)`

SetDisplayColumns sets DisplayColumns field to given value.

### HasDisplayColumns

`func (o *ExportEventLogListVO) HasDisplayColumns() bool`

HasDisplayColumns returns a boolean if a field has been set.

### GetEndTime

`func (o *ExportEventLogListVO) GetEndTime() int64`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *ExportEventLogListVO) GetEndTimeOk() (*int64, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *ExportEventLogListVO) SetEndTime(v int64)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *ExportEventLogListVO) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.

### GetFilters

`func (o *ExportEventLogListVO) GetFilters() map[string]map[string]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ExportEventLogListVO) GetFiltersOk() (*map[string]map[string]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ExportEventLogListVO) SetFilters(v map[string]map[string]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ExportEventLogListVO) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetFormat

`func (o *ExportEventLogListVO) GetFormat() int32`

GetFormat returns the Format field if non-nil, zero value otherwise.

### GetFormatOk

`func (o *ExportEventLogListVO) GetFormatOk() (*int32, bool)`

GetFormatOk returns a tuple with the Format field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFormat

`func (o *ExportEventLogListVO) SetFormat(v int32)`

SetFormat sets Format field to given value.


### GetLogIds

`func (o *ExportEventLogListVO) GetLogIds() []string`

GetLogIds returns the LogIds field if non-nil, zero value otherwise.

### GetLogIdsOk

`func (o *ExportEventLogListVO) GetLogIdsOk() (*[]string, bool)`

GetLogIdsOk returns a tuple with the LogIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogIds

`func (o *ExportEventLogListVO) SetLogIds(v []string)`

SetLogIds sets LogIds field to given value.

### HasLogIds

`func (o *ExportEventLogListVO) HasLogIds() bool`

HasLogIds returns a boolean if a field has been set.

### GetMode

`func (o *ExportEventLogListVO) GetMode() int32`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *ExportEventLogListVO) GetModeOk() (*int32, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *ExportEventLogListVO) SetMode(v int32)`

SetMode sets Mode field to given value.


### GetSearchKey

`func (o *ExportEventLogListVO) GetSearchKey() string`

GetSearchKey returns the SearchKey field if non-nil, zero value otherwise.

### GetSearchKeyOk

`func (o *ExportEventLogListVO) GetSearchKeyOk() (*string, bool)`

GetSearchKeyOk returns a tuple with the SearchKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchKey

`func (o *ExportEventLogListVO) SetSearchKey(v string)`

SetSearchKey sets SearchKey field to given value.

### HasSearchKey

`func (o *ExportEventLogListVO) HasSearchKey() bool`

HasSearchKey returns a boolean if a field has been set.

### GetSelectAll

`func (o *ExportEventLogListVO) GetSelectAll() bool`

GetSelectAll returns the SelectAll field if non-nil, zero value otherwise.

### GetSelectAllOk

`func (o *ExportEventLogListVO) GetSelectAllOk() (*bool, bool)`

GetSelectAllOk returns a tuple with the SelectAll field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectAll

`func (o *ExportEventLogListVO) SetSelectAll(v bool)`

SetSelectAll sets SelectAll field to given value.

### HasSelectAll

`func (o *ExportEventLogListVO) HasSelectAll() bool`

HasSelectAll returns a boolean if a field has been set.

### GetSorts

`func (o *ExportEventLogListVO) GetSorts() map[string]string`

GetSorts returns the Sorts field if non-nil, zero value otherwise.

### GetSortsOk

`func (o *ExportEventLogListVO) GetSortsOk() (*map[string]string, bool)`

GetSortsOk returns a tuple with the Sorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSorts

`func (o *ExportEventLogListVO) SetSorts(v map[string]string)`

SetSorts sets Sorts field to given value.

### HasSorts

`func (o *ExportEventLogListVO) HasSorts() bool`

HasSorts returns a boolean if a field has been set.

### GetStartTime

`func (o *ExportEventLogListVO) GetStartTime() int64`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *ExportEventLogListVO) GetStartTimeOk() (*int64, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *ExportEventLogListVO) SetStartTime(v int64)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *ExportEventLogListVO) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


