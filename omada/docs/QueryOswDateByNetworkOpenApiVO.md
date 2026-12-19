# QueryOswDateByNetworkOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AsyncColumns** | Pointer to **string** | The columns that are loaded asynchronously. Data for these columns is neither queried nor returned by the current request. | [optional] 
**AutoDiscover** | Pointer to **int32** | Whether device auto-discovery is supported (optional): 0: not supported; 1: supported (default). | [optional] 
**DisplayColumns** | Pointer to **string** | A JSON string array of column keys to export when mode is current display columns, for example [\&quot;key\&quot;,\&quot;level\&quot;,\&quot;content\&quot;,\&quot;time\&quot;]. | [optional] 
**Filters** | Pointer to **map[string]map[string]interface{}** | Filter conditions in key/value form. The map key is a filterable field name; the map value is the required filter condition. | [optional] 
**LanNetworkIds** | Pointer to **[]string** | The list of LAN network IDs. | [optional] 
**Mode** | Pointer to **int32** | The export column mode: 0: all columns; 1: current display columns; 2: default columns. | [optional] 
**MultiSearchMap** | Pointer to **map[string]string** | Multiple search conditions in key/value form. The map key is a searchable field name; the map value is the search keyword. | [optional] 
**Offset** | Pointer to **int64** | The number of records to skip (optional). When provided, offset takes precedence over page and pageSize for determining the skip count. | [optional] 
**Page** | Pointer to **int32** | The current page number, starting from 1. Values less than or equal to 0 are reset to 1. Defaults to 1. | [optional] [default to 1]
**PageSize** | Pointer to **int32** | The number of records per page. Values less than or equal to 0 are reset to 10. Defaults to 10. | [optional] [default to 10]
**SearchField** | Pointer to **string** | The search fields separated by commas, for example \&quot;clientMac,clientName\&quot;. When null, the default search fields are used. | [optional] 
**SearchKey** | Pointer to **string** | The keyword used to search within the default search fields. | [optional] 
**Sorts** | Pointer to **map[string]string** | Sort rules in key/value form. The map key is a sortable field name; the map value is asc or desc. | [optional] 

## Methods

### NewQueryOswDateByNetworkOpenApiVO

`func NewQueryOswDateByNetworkOpenApiVO() *QueryOswDateByNetworkOpenApiVO`

NewQueryOswDateByNetworkOpenApiVO instantiates a new QueryOswDateByNetworkOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQueryOswDateByNetworkOpenApiVOWithDefaults

`func NewQueryOswDateByNetworkOpenApiVOWithDefaults() *QueryOswDateByNetworkOpenApiVO`

NewQueryOswDateByNetworkOpenApiVOWithDefaults instantiates a new QueryOswDateByNetworkOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAsyncColumns

`func (o *QueryOswDateByNetworkOpenApiVO) GetAsyncColumns() string`

GetAsyncColumns returns the AsyncColumns field if non-nil, zero value otherwise.

### GetAsyncColumnsOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetAsyncColumnsOk() (*string, bool)`

GetAsyncColumnsOk returns a tuple with the AsyncColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsyncColumns

`func (o *QueryOswDateByNetworkOpenApiVO) SetAsyncColumns(v string)`

SetAsyncColumns sets AsyncColumns field to given value.

### HasAsyncColumns

`func (o *QueryOswDateByNetworkOpenApiVO) HasAsyncColumns() bool`

HasAsyncColumns returns a boolean if a field has been set.

### GetAutoDiscover

`func (o *QueryOswDateByNetworkOpenApiVO) GetAutoDiscover() int32`

GetAutoDiscover returns the AutoDiscover field if non-nil, zero value otherwise.

### GetAutoDiscoverOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetAutoDiscoverOk() (*int32, bool)`

GetAutoDiscoverOk returns a tuple with the AutoDiscover field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutoDiscover

`func (o *QueryOswDateByNetworkOpenApiVO) SetAutoDiscover(v int32)`

SetAutoDiscover sets AutoDiscover field to given value.

### HasAutoDiscover

`func (o *QueryOswDateByNetworkOpenApiVO) HasAutoDiscover() bool`

HasAutoDiscover returns a boolean if a field has been set.

### GetDisplayColumns

`func (o *QueryOswDateByNetworkOpenApiVO) GetDisplayColumns() string`

GetDisplayColumns returns the DisplayColumns field if non-nil, zero value otherwise.

### GetDisplayColumnsOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetDisplayColumnsOk() (*string, bool)`

GetDisplayColumnsOk returns a tuple with the DisplayColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayColumns

`func (o *QueryOswDateByNetworkOpenApiVO) SetDisplayColumns(v string)`

SetDisplayColumns sets DisplayColumns field to given value.

### HasDisplayColumns

`func (o *QueryOswDateByNetworkOpenApiVO) HasDisplayColumns() bool`

HasDisplayColumns returns a boolean if a field has been set.

### GetFilters

`func (o *QueryOswDateByNetworkOpenApiVO) GetFilters() map[string]map[string]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetFiltersOk() (*map[string]map[string]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *QueryOswDateByNetworkOpenApiVO) SetFilters(v map[string]map[string]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *QueryOswDateByNetworkOpenApiVO) HasFilters() bool`

HasFilters returns a boolean if a field has been set.

### GetLanNetworkIds

`func (o *QueryOswDateByNetworkOpenApiVO) GetLanNetworkIds() []string`

GetLanNetworkIds returns the LanNetworkIds field if non-nil, zero value otherwise.

### GetLanNetworkIdsOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetLanNetworkIdsOk() (*[]string, bool)`

GetLanNetworkIdsOk returns a tuple with the LanNetworkIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLanNetworkIds

`func (o *QueryOswDateByNetworkOpenApiVO) SetLanNetworkIds(v []string)`

SetLanNetworkIds sets LanNetworkIds field to given value.

### HasLanNetworkIds

`func (o *QueryOswDateByNetworkOpenApiVO) HasLanNetworkIds() bool`

HasLanNetworkIds returns a boolean if a field has been set.

### GetMode

`func (o *QueryOswDateByNetworkOpenApiVO) GetMode() int32`

GetMode returns the Mode field if non-nil, zero value otherwise.

### GetModeOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetModeOk() (*int32, bool)`

GetModeOk returns a tuple with the Mode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMode

`func (o *QueryOswDateByNetworkOpenApiVO) SetMode(v int32)`

SetMode sets Mode field to given value.

### HasMode

`func (o *QueryOswDateByNetworkOpenApiVO) HasMode() bool`

HasMode returns a boolean if a field has been set.

### GetMultiSearchMap

`func (o *QueryOswDateByNetworkOpenApiVO) GetMultiSearchMap() map[string]string`

GetMultiSearchMap returns the MultiSearchMap field if non-nil, zero value otherwise.

### GetMultiSearchMapOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetMultiSearchMapOk() (*map[string]string, bool)`

GetMultiSearchMapOk returns a tuple with the MultiSearchMap field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiSearchMap

`func (o *QueryOswDateByNetworkOpenApiVO) SetMultiSearchMap(v map[string]string)`

SetMultiSearchMap sets MultiSearchMap field to given value.

### HasMultiSearchMap

`func (o *QueryOswDateByNetworkOpenApiVO) HasMultiSearchMap() bool`

HasMultiSearchMap returns a boolean if a field has been set.

### GetOffset

`func (o *QueryOswDateByNetworkOpenApiVO) GetOffset() int64`

GetOffset returns the Offset field if non-nil, zero value otherwise.

### GetOffsetOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetOffsetOk() (*int64, bool)`

GetOffsetOk returns a tuple with the Offset field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOffset

`func (o *QueryOswDateByNetworkOpenApiVO) SetOffset(v int64)`

SetOffset sets Offset field to given value.

### HasOffset

`func (o *QueryOswDateByNetworkOpenApiVO) HasOffset() bool`

HasOffset returns a boolean if a field has been set.

### GetPage

`func (o *QueryOswDateByNetworkOpenApiVO) GetPage() int32`

GetPage returns the Page field if non-nil, zero value otherwise.

### GetPageOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetPageOk() (*int32, bool)`

GetPageOk returns a tuple with the Page field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPage

`func (o *QueryOswDateByNetworkOpenApiVO) SetPage(v int32)`

SetPage sets Page field to given value.

### HasPage

`func (o *QueryOswDateByNetworkOpenApiVO) HasPage() bool`

HasPage returns a boolean if a field has been set.

### GetPageSize

`func (o *QueryOswDateByNetworkOpenApiVO) GetPageSize() int32`

GetPageSize returns the PageSize field if non-nil, zero value otherwise.

### GetPageSizeOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetPageSizeOk() (*int32, bool)`

GetPageSizeOk returns a tuple with the PageSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageSize

`func (o *QueryOswDateByNetworkOpenApiVO) SetPageSize(v int32)`

SetPageSize sets PageSize field to given value.

### HasPageSize

`func (o *QueryOswDateByNetworkOpenApiVO) HasPageSize() bool`

HasPageSize returns a boolean if a field has been set.

### GetSearchField

`func (o *QueryOswDateByNetworkOpenApiVO) GetSearchField() string`

GetSearchField returns the SearchField field if non-nil, zero value otherwise.

### GetSearchFieldOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetSearchFieldOk() (*string, bool)`

GetSearchFieldOk returns a tuple with the SearchField field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchField

`func (o *QueryOswDateByNetworkOpenApiVO) SetSearchField(v string)`

SetSearchField sets SearchField field to given value.

### HasSearchField

`func (o *QueryOswDateByNetworkOpenApiVO) HasSearchField() bool`

HasSearchField returns a boolean if a field has been set.

### GetSearchKey

`func (o *QueryOswDateByNetworkOpenApiVO) GetSearchKey() string`

GetSearchKey returns the SearchKey field if non-nil, zero value otherwise.

### GetSearchKeyOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetSearchKeyOk() (*string, bool)`

GetSearchKeyOk returns a tuple with the SearchKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchKey

`func (o *QueryOswDateByNetworkOpenApiVO) SetSearchKey(v string)`

SetSearchKey sets SearchKey field to given value.

### HasSearchKey

`func (o *QueryOswDateByNetworkOpenApiVO) HasSearchKey() bool`

HasSearchKey returns a boolean if a field has been set.

### GetSorts

`func (o *QueryOswDateByNetworkOpenApiVO) GetSorts() map[string]string`

GetSorts returns the Sorts field if non-nil, zero value otherwise.

### GetSortsOk

`func (o *QueryOswDateByNetworkOpenApiVO) GetSortsOk() (*map[string]string, bool)`

GetSortsOk returns a tuple with the Sorts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSorts

`func (o *QueryOswDateByNetworkOpenApiVO) SetSorts(v map[string]string)`

SetSorts sets Sorts field to given value.

### HasSorts

`func (o *QueryOswDateByNetworkOpenApiVO) HasSorts() bool`

HasSorts returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


