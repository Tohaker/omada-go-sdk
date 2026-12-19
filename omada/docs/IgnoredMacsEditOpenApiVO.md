# IgnoredMacsEditOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AnomalyCode** | **string** | For the values of Anomaly event code, refer to section 7.7.2.1 of the OpenAPI Access Guide | 
**ObjectList** | Pointer to [**[]ObjectItem**](ObjectItem.md) | List of objects, each carrying a single MAC address to add to or remove from the ignore list. | [optional] 

## Methods

### NewIgnoredMacsEditOpenApiVO

`func NewIgnoredMacsEditOpenApiVO(anomalyCode string, ) *IgnoredMacsEditOpenApiVO`

NewIgnoredMacsEditOpenApiVO instantiates a new IgnoredMacsEditOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewIgnoredMacsEditOpenApiVOWithDefaults

`func NewIgnoredMacsEditOpenApiVOWithDefaults() *IgnoredMacsEditOpenApiVO`

NewIgnoredMacsEditOpenApiVOWithDefaults instantiates a new IgnoredMacsEditOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAnomalyCode

`func (o *IgnoredMacsEditOpenApiVO) GetAnomalyCode() string`

GetAnomalyCode returns the AnomalyCode field if non-nil, zero value otherwise.

### GetAnomalyCodeOk

`func (o *IgnoredMacsEditOpenApiVO) GetAnomalyCodeOk() (*string, bool)`

GetAnomalyCodeOk returns a tuple with the AnomalyCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnomalyCode

`func (o *IgnoredMacsEditOpenApiVO) SetAnomalyCode(v string)`

SetAnomalyCode sets AnomalyCode field to given value.


### GetObjectList

`func (o *IgnoredMacsEditOpenApiVO) GetObjectList() []ObjectItem`

GetObjectList returns the ObjectList field if non-nil, zero value otherwise.

### GetObjectListOk

`func (o *IgnoredMacsEditOpenApiVO) GetObjectListOk() (*[]ObjectItem, bool)`

GetObjectListOk returns a tuple with the ObjectList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetObjectList

`func (o *IgnoredMacsEditOpenApiVO) SetObjectList(v []ObjectItem)`

SetObjectList sets ObjectList field to given value.

### HasObjectList

`func (o *IgnoredMacsEditOpenApiVO) HasObjectList() bool`

HasObjectList returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


