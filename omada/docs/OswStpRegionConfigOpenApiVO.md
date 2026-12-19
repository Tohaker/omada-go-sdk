# OswStpRegionConfigOpenApiVO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Region name, should contain 0 to 32 characters. Only letters, digits, spaces and _ - @ : / . are allowed. | [optional] 
**Revision** | **int32** | Revision | 

## Methods

### NewOswStpRegionConfigOpenApiVO

`func NewOswStpRegionConfigOpenApiVO(revision int32, ) *OswStpRegionConfigOpenApiVO`

NewOswStpRegionConfigOpenApiVO instantiates a new OswStpRegionConfigOpenApiVO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOswStpRegionConfigOpenApiVOWithDefaults

`func NewOswStpRegionConfigOpenApiVOWithDefaults() *OswStpRegionConfigOpenApiVO`

NewOswStpRegionConfigOpenApiVOWithDefaults instantiates a new OswStpRegionConfigOpenApiVO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *OswStpRegionConfigOpenApiVO) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OswStpRegionConfigOpenApiVO) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OswStpRegionConfigOpenApiVO) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OswStpRegionConfigOpenApiVO) HasName() bool`

HasName returns a boolean if a field has been set.

### GetRevision

`func (o *OswStpRegionConfigOpenApiVO) GetRevision() int32`

GetRevision returns the Revision field if non-nil, zero value otherwise.

### GetRevisionOk

`func (o *OswStpRegionConfigOpenApiVO) GetRevisionOk() (*int32, bool)`

GetRevisionOk returns a tuple with the Revision field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRevision

`func (o *OswStpRegionConfigOpenApiVO) SetRevision(v int32)`

SetRevision sets Revision field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


